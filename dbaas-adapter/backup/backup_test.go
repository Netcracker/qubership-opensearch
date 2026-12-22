// Copyright 2024-2025 NetCracker Technology Corporation
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package backup

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/Netcracker/dbaas-opensearch-adapter/common"
	"github.com/Netcracker/qubership-dbaas-adapter-core/pkg/dao"
	"github.com/stretchr/testify/assert"
)

var backupProvider BackupProvider
var ctx context.Context

var opensearchClient *common.ClientStub

func TestMain(m *testing.M) {
	setup()
	code := m.Run()
	shutdown()
	os.Exit(code)
}

func setup() {
	opensearchClient = common.NewClient()
	curatorClient := &http.Client{
		Transport: &common.TransportStub{},
	}
	backupProvider = *NewBackupProvider(opensearchClient, curatorClient, "snapshots")
	ctx = context.WithValue(context.Background(), common.RequestIdKey, common.GenerateUUID())
}

func shutdown() {
	backupProvider.client = nil
}

func TestCreateBackup(t *testing.T) {
	dbs := []string{"db1", "db2"}
	backupId, err := backupProvider.CollectBackup(dbs, ctx)
	assert.Contains(t, backupId, "20240322T091826")
	assert.Nil(t, err)
}

func TestRestoreBackup(t *testing.T) {
	dbs := []string{"db1", "db2"}
	restoreInfo, err := backupProvider.RestoreBackup("dbaas_1_1", dbs, "snapshots", false, ctx)
	assert.Nil(t, err)
	assert.Nil(t, restoreInfo)
}

func TestRestoreBackupWithEmptyDatabasePrefixes(t *testing.T) {
	dbs := []string{}
	restoreInfo, err := backupProvider.RestoreBackup("dbaas_1_1", dbs, "snapshots", false, context.Background())
	assert.Nil(t, restoreInfo)
	assert.NotNil(t, err)
}

func TestRestoreBackupV2GeneratesNewDatabaseName(t *testing.T) {
	provider, capturedBody := newRestoreTestProvider(t)

	restoreRequest := dao.CreateRestoreRequest{
		StorageName: "default",
		BlobPath:    "tmp/a/b/c",
		Databases: []dao.RestoreMapping{
			{
				MicroserviceName: "microservice-1",
				Namespace:        "namespace-1",
				DatabaseName:     "old_database_name_20240322091826",
			},
		},
	}

	restoreResponse, found, err := provider.restoreBackupV2WithSkipUsersRecovery(ctx, "backup-id-1", restoreRequest, false)
	assert.NoError(t, err)
	assert.True(t, found)
	if !assert.NotNil(t, restoreResponse) {
		return
	}
	assert.Len(t, restoreResponse.Databases, 1)

	newName := restoreResponse.Databases[0].DatabaseName
	previousName := restoreResponse.Databases[0].PreviousDatabaseName
	if assert.NotNil(t, previousName) {
		assert.Equal(t, "old_database_name_20240322091826", *previousName)
	}
	assert.NotEqual(t, "old_database_name_20240322091826", newName)
	assert.True(t, strings.HasPrefix(newName, "microservice-1_namespace-1_"),
		"generated name %q doesn't start with the microservice and namespace prefix", newName)

	var daemonRequest restoreRequestV2WithSkipUsers
	assert.NoError(t, json.Unmarshal([]byte(*capturedBody), &daemonRequest))
	assert.Len(t, daemonRequest.Databases, 1)
	assert.Equal(t, "old_database_name_20240322091826", daemonRequest.Databases[0].PreviousDatabaseName)
	assert.Equal(t, newName, daemonRequest.Databases[0].DatabaseName)
	assert.Equal(t, "true", daemonRequest.CustomVars["skip_users_recovery"])
}

func TestRestoreBackupV2GeneratesNewDatabaseNameFromPrefix(t *testing.T) {
	provider, capturedBody := newRestoreTestProvider(t)

	prefix := "custom_prefix"
	restoreRequest := dao.CreateRestoreRequest{
		StorageName: "default",
		BlobPath:    "tmp/a/b/c",
		Databases: []dao.RestoreMapping{
			{
				MicroserviceName: "microservice-1",
				Namespace:        "namespace-1",
				DatabaseName:     "old_database_name",
				Prefix:           &prefix,
			},
		},
	}

	restoreResponse, found, err := provider.restoreBackupV2WithSkipUsersRecovery(ctx, "backup-id-1", restoreRequest, false)
	assert.NoError(t, err)
	assert.True(t, found)
	if !assert.NotNil(t, restoreResponse) {
		return
	}
	assert.Len(t, restoreResponse.Databases, 1)

	newName := restoreResponse.Databases[0].DatabaseName
	assert.NotEqual(t, "old_database_name", newName)
	assert.True(t, strings.HasPrefix(newName, "custom_prefix"),
		"generated name %q doesn't start with the provided prefix", newName)
	assert.NotContains(t, newName, "-")

	var daemonRequest restoreRequestV2WithSkipUsers
	assert.NoError(t, json.Unmarshal([]byte(*capturedBody), &daemonRequest))
	assert.Len(t, daemonRequest.Databases, 1)
	assert.Equal(t, newName, daemonRequest.Databases[0].DatabaseName)
}

// newRestoreTestProvider creates a BackupProvider pointed at a stub backup
// daemon that records the restore request and returns a valid restore response
// without the databases section, so the adapter's pre-filled response is kept.
func newRestoreTestProvider(t *testing.T) (*BackupProvider, *string) {
	t.Helper()
	capturedBody := new(string)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		*capturedBody = string(body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"restoreId":"restore-id-1","creationTime":"2026-12-21T00:00:00Z","storageName":"default","blobPath":"tmp/a/b/c"}`))
	}))
	t.Cleanup(server.Close)

	originalAddress := backupServiceAddress
	backupServiceAddress = server.URL
	t.Cleanup(func() { backupServiceAddress = originalAddress })

	return NewBackupProvider(opensearchClient, server.Client(), "snapshots"), capturedBody
}
