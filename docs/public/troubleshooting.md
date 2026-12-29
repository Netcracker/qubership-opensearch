<!-- TOC -->
  * [Cluster Health](#cluster-health)
    * [Description](#description)
    * [Alerts](#alerts)
    * [Stack trace](#stack-trace)
    * [How to solve](#how-to-solve)
    * [Recommendations](#recommendations)
  * [Cluster Status](#cluster-status)
    * [Description](#description-1)
    * [Alerts](#alerts-1)
    * [Stack trace](#stack-trace-1)
    * [How to solve](#how-to-solve-1)
    * [Recommendations](#recommendations-1)
  * [Cluster Status is N/A](#cluster-status-is-na)
    * [Description](#description-2)
    * [Alerts](#alerts-2)
    * [Stack trace](#stack-trace-2)
    * [How to solve](#how-to-solve-2)
    * [Recommendations](#recommendations-2)
  * [Cluster Status is Failed or Degraded](#cluster-status-is-failed-or-degraded)
    * [Description](#description-3)
    * [Alerts](#alerts-3)
    * [Stack trace](#stack-trace-3)
    * [How to solve](#how-to-solve-3)
    * [Recommendations](#recommendations-3)
  * [Last Backup Has Failed](#last-backup-has-failed)
    * [Description](#description-4)
    * [Alerts](#alerts-4)
    * [Stack trace](#stack-trace-4)
    * [How to solve](#how-to-solve-4)
    * [Recommendations](#recommendations-4)
  * [Data Nodes are Out of Space](#data-nodes-are-out-of-space)
    * [Description](#description-5)
    * [Alerts](#alerts-5)
    * [Stack trace](#stack-trace-5)
    * [How to solve](#how-to-solve-5)
    * [Recommendations](#recommendations-5)
  * [Lack of Resources](#lack-of-resources)
    * [Description](#description-6)
    * [Alerts](#alerts-6)
    * [Stack trace](#stack-trace-6)
    * [How to solve](#how-to-solve-6)
    * [Recommendations](#recommendations-6)
  * [OpenSearch Fails Down with CircuitBreakingException](#opensearch-fails-down-with-circuitbreakingexception)
    * [Description](#description-7)
    * [Alerts](#alerts-7)
    * [Stack trace](#stack-trace-7)
    * [How to solve](#how-to-solve-7)
    * [Recommendations](#recommendations-7)
  * [Data Files are Corrupted On Primary Shard](#data-files-are-corrupted-on-primary-shard)
    * [Description](#description-8)
    * [Alerts](#alerts-8)
    * [Stack trace](#stack-trace-8)
    * [How to solve](#how-to-solve-8)
    * [Recommendations](#recommendations-8)
  * [Data Files are Corrupted On Replica Shard](#data-files-are-corrupted-on-replica-shard)
    * [Description](#description-9)
    * [Alerts](#alerts-9)
    * [Stack trace](#stack-trace-9)
    * [How to solve](#how-to-solve-9)
    * [Recommendations](#recommendations-9)
  * [Data Files are Corrupted On Entire Index](#data-files-are-corrupted-on-entire-index)
    * [Description](#description-10)
    * [Alerts](#alerts-10)
    * [Stack trace](#stack-trace-10)
    * [How to solve](#how-to-solve-10)
    * [Recommendations](#recommendations-10)
  * [Translog Corrupted](#translog-corrupted)
    * [Description](#description-11)
    * [Alerts](#alerts-11)
    * [Stack trace](#stack-trace-11)
    * [How to solve](#how-to-solve-11)
    * [Recommendations](#recommendations-11)
  * [New Master Cannot Be Elected](#new-master-cannot-be-elected)
    * [Description](#description-12)
    * [Alerts](#alerts-12)
    * [Stack trace](#stack-trace-12)
    * [How to solve](#how-to-solve-12)
    * [Recommendations](#recommendations-12)
  * [Elected Master Is Crashed](#elected-master-is-crashed)
    * [Description](#description-13)
    * [Alerts](#alerts-13)
    * [Stack trace](#stack-trace-13)
    * [How to solve](#how-to-solve-13)
    * [Recommendations](#recommendations-13)
  * [Problem During Replication](#problem-during-replication)
    * [Description](#description-14)
    * [Alerts](#alerts-14)
    * [Stack trace](#stack-trace-14)
    * [How to solve](#how-to-solve-14)
    * [Recommendations](#recommendations-14)
  * [Primary Shard Is Down During User Request](#primary-shard-is-down-during-user-request)
    * [Description](#description-15)
    * [Alerts](#alerts-15)
    * [Stack trace](#stack-trace-15)
    * [How to solve](#how-to-solve-15)
    * [Recommendations](#recommendations-15)
  * [Network Connection Is Lost and Restored](#network-connection-is-lost-and-restored)
    * [Description](#description-16)
    * [Alerts](#alerts-16)
    * [Stack trace](#stack-trace-16)
    * [How to solve](#how-to-solve-16)
    * [Recommendations](#recommendations-16)
  * [Availability Zone Outage](#availability-zone-outage)
    * [Description](#description-17)
    * [Alerts](#alerts-17)
    * [Stack](#stack)
    * [How to solve](#how-to-solve-17)
    * [Recommendations](#recommendations-17)
  * [Availability Zone Shutdown and Startup](#availability-zone-shutdown-and-startup)
    * [Description](#description-18)
    * [Alerts](#alerts-18)
    * [Stack trace](#stack-trace-17)
    * [How to solve](#how-to-solve-18)
    * [Recommendations](#recommendations-18)
  * [Readiness Probe Failed](#readiness-probe-failed)
    * [Description](#description-19)
    * [Alerts](#alerts-19)
    * [Stack trace](#stack-trace-18)
    * [How to solve](#how-to-solve-19)
    * [Recommendations](#recommendations-19)
  * [Liveness Probe Failed](#liveness-probe-failed)
    * [Description](#description-20)
    * [Alerts](#alerts-20)
    * [Stack trace](#stack-trace-19)
    * [How to solve](#how-to-solve-20)
    * [Recommendations](#recommendations-20)
  * [Max Virtual Memory Is Too Low](#max-virtual-memory-is-too-low)
    * [Description](#description-21)
    * [Alerts](#alerts-21)
    * [Stack trace](#stack-trace-20)
    * [How to solve](#how-to-solve-21)
    * [Recommendations](#recommendations-21)
  * [Container Failed with Error: container has runAsNonRoot and image will run as root](#container-failed-with-error-container-has-runasnonroot-and-image-will-run-as-root)
    * [Description](#description-22)
    * [Alerts](#alerts-22)
    * [Stack trace](#stack-trace-21)
    * [How to solve](#how-to-solve-22)
    * [Recommendations](#recommendations-22)
  * [CRD Creation Failed on OpenShift 3.11](#crd-creation-failed-on-openshift-311)
    * [Description](#description-23)
    * [Alerts](#alerts-23)
    * [Stack trace](#stack-trace-22)
    * [How to solve](#how-to-solve-23)
    * [Recommendations](#recommendations-23)
  * [Operator Fails with Unauthorized Code on OpenSearch Readiness Check](#operator-fails-with-unauthorized-code-on-opensearch-readiness-check)
    * [Description](#description-24)
    * [Alerts](#alerts-24)
    * [Stack trace](#stack-trace-23)
    * [How to solve](#how-to-solve-24)
    * [Recommendations](#recommendations-24)
  * [OpenSearch Does Not Start with "Not yet initialized" Error](#opensearch-does-not-start-with-not-yet-initialized-error)
    * [Description](#description-25)
    * [Alerts](#alerts-25)
    * [Stack trace](#stack-trace-24)
    * [How to solve](#how-to-solve-25)
    * [Recommendations](#recommendations-25)
  * [OpenSearch Starts Failing With TLS Certificate Error](#opensearch-starts-failing-with-tls-certificate-error)
    * [Description](#description-26)
    * [Alerts](#alerts-26)
    * [Stack trace](#stack-trace-25)
    * [How to solve](#how-to-solve-26)
    * [Recommendations](#recommendations-26)
  * [OpenSearch Clients Fail with Authentication Error](#opensearch-clients-fail-with-authentication-error)
    * [Description](#description-27)
    * [Alerts](#alerts-27)
    * [Stack trace](#stack-trace-26)
    * [How to solve](#how-to-solve-27)
    * [Recommendations](#recommendations-27)
  * [DBaaS Adapter.DBaaS Adapter Status Is Down/Warning](#dbaas-adapterdbaas-adapter-status-is-downwarning)
    * [Description](#description-28)
    * [Alerts](#alerts-28)
    * [Stack trace](#stack-trace-27)
    * [How to solve](#how-to-solve-28)
    * [Recommendations](#recommendations-28)
  * [DBaaS Adapter.DBaaS Adapter Status Is Problem](#dbaas-adapterdbaas-adapter-status-is-problem)
    * [Description](#description-29)
    * [Alerts](#alerts-29)
    * [Stack trace](#stack-trace-28)
    * [How to solve](#how-to-solve-29)
    * [Recommendations](#recommendations-29)
  * [OpenSearch Disaster Recovery Health Has Status "DEGRADED"](#opensearch-disaster-recovery-health-has-status-degraded)
    * [Description](#description-30)
    * [Alerts](#alerts-30)
    * [Stack trace](#stack-trace-29)
    * [How to solve](#how-to-solve-30)
    * [Recommendations](#recommendations-30)
  * [ResourceAlreadyExistsException: task with ID {replication:index:test_index} already exist](#resourcealreadyexistsexception-task-with-id-replicationindextest_index-already-exist)
    * [Description](#description-31)
    * [Alerts](#alerts-31)
    * [Stack trace](#stack-trace-30)
    * [How to solve](#how-to-solve-31)
    * [Recommendations](#recommendations-31)
  * [Index Is Not Replicated To Standby Side Without Any Errors](#index-is-not-replicated-to-standby-side-without-any-errors)
    * [Description](#description-32)
    * [Alerts](#alerts-32)
    * [Stack trace](#stack-trace-31)
    * [How to solve](#how-to-solve-32)
    * [Recommendations](#recommendations-32)
  * [No permissions after change password](#no-permissions-after-change-password)
    * [Description](#description-33)
    * [Alerts](#alerts-33)
    * [Stack trace](#stack-trace-32)
    * [How to solve](#how-to-solve-33)
  * [Database Cannot be Created Due to Prefix Intersection](#database-cannot-be-created-due-to-prefix-intersection)
    * [Description](#description-34)
    * [Alerts](#alerts-34)
    * [How to solve](#how-to-solve-34)
  * [Maximum Shards Open Limit Reached](#maximum-shards-open-limit-reached)
    * [Description](#description-35)
    * [Alerts](#alerts-35)
    * [Stack trace](#stack-trace-33)
    * [How to solve](#how-to-solve-35)
    * [Recommendations](#recommendations-33)
  * [Upgrade Failed Due to Pre-Deploy Migration Hook](#upgrade-failed-due-to-pre-deploy-migration-hook)
    * [Description](#description-36)
    * [Stack trace](#stack-trace-34)
    * [How to solve](#how-to-solve-36)
    * [Recommendations](#recommendations-34)
  * [Declarative DBaaS Registration Issues](#declarative-dbaas-registration-issues)
    * [Description](#description-38)
    * [Alerts](#alerts-37)
    * [Stack trace](#stack-trace-35)
    * [How to solve](#how-to-solve-38)
    * [Recommendations](#recommendations-36)
  * [Deployment Fails Because PVC Was Changed by the PVC Resizer Job](#deployment-fails-because-pvc-was-changed-by-the-pvc-resizer-job)
    * [Description](#description-39)
    * [Alerts](#alerts-38)
    * [Stack trace](#stack-trace-36)
    * [How to solve](#how-to-solve-39)
    * [Recommendations](#recommendations-37)
<!-- TOC -->

## Cluster Health

### Description

OpenSearch provides a default metric that indicates cluster state. It is called **cluster health**. To check the health of the cluster, the cluster health API can be used.

For more information on the cluster health API, refer to the official OpenSearch documentation, _Cluster Health_ [https://opensearch.org/docs/latest/opensearch/rest-api/cluster-health](https://opensearch.org/docs/latest/opensearch/rest-api/cluster-health).

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

Not applicable

### How to solve

Not applicable

### Recommendations

To check the health of the cluster, the following API can be used:

```sh
curl -XGET http://localhost:9200/_cluster/health
```

## Cluster Status

### Description

Cluster status is a custom metric that can be found on the **Cluster status** panel in Grafana. Possible values for cluster status are:

* `UP` - Cluster health status is GREEN and all nodes working.
* `DEGRADED` - Cluster has YELLOW health status or one node is failed.
* `FAILED` - Cluster has RED health status.

### Alerts

* [OpenSearchIsDegradedAlert](./alerts.md#opensearchisdegradedalert)

### Stack trace

Not applicable

### How to solve

Not applicable

### Recommendations

Not applicable

## Cluster Status is N/A

### Description

**N/A** status while monitoring indicates that the OpenSearch cluster is unreachable.

The main cause is any of the following:

* The cluster is down.
* The monitoring agent is not deployed.
* The monitoring agent is down.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

Not applicable

### How to solve

To resolve the issue, navigate to the OpenShift console and check the service state.

### Recommendations

In the simplest scenario, starting the service solves the issue. In the event of a permanent failure, try to redeploy the cluster or recover it from the backup.

## Cluster Status is Failed or Degraded

### Description

`Failed` status indicates that one or more primary shards is not allocated in the cluster. `Degraded` status means that one or more replica shards is missing.

This can happen when a node drops off the cluster for some reason. This could be due to disk failure, lack of memory or CPU, long garbage collection time, availability zone outage, and so on.

To check the health of the cluster, use the following API:

```sh
curl -XGET http://localhost:9200/_cluster/health
```

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)
* [OpenSearchIsDegradedAlert](./alerts.md#opensearchisdegradedalert)

### Stack trace

Not applicable

### How to solve

To identify the reason for the node failure, check the monitoring dashboard for any unusual changes that may have occurred around the same time the node failed.
When the problem is localized, go to the appropriate problem description and follow the relevant troubleshooting procedure to fix it.

After the node is fixed, its shards remain in an initializing state before they transition back to active status.
During this initialization period, the cluster state may change from `up` to `degraded` or `failed` until the shards on the recovering node regain active status.
In many cases, a brief status change to `degraded` or `failed` may not require any additional actions.

If it is a permanent failure, and the node cannot be recovered, new nodes can be added, after which OpenSearch recovers data from any available replica shards.
Replica shards can be promoted to primary shards and redistributed on the new nodes.

### Recommendations

For more information on OpenSearch clusters, refer to the official OpenSearch documentation [https://opensearch.org/docs/latest/opensearch/rest-api/cluster-health].

The following scenarios are examples of permanent failures:

* [Disk failure on one node](scenarios/disk_failure_on_one_node.md)
* [Disk failure on all nodes](scenarios/disk_failure_on_all_nodes.md)

If both the primary and replica copy of a shard are lost, data can be recovered from backup.

## Last Backup Has Failed

### Description

The last OpenSearch backup has finished with `Failed` status.

### Alerts

* [OpenSearchLastBackupHasFailedAlert](./alerts.md#opensearchlastbackuphasfailedalert)

### Stack trace

```text
2024-05-09T08:47:56+0000 ERROR [Backup] [140038667422520] - Execution of '['python3', '/opt/elasticsearch-curator/restore.py', '/backup-storage/granular/20240509T084319', '-d', '["backup-test-opmabwrtuddiscy"]', '-clean', 'false']' was finished with non zero exit code: 1
```

### How to solve

Check that OpenSearch curator pod exists and is up. If OpenSearch curator is down, restart appropriate deployment. If curator pod is up, check its state by the following command from pod's terminal:

```bash
curl -XGET http://localhost:8080/health
```

### Recommendations

Not applicable

## Data Nodes are Out of Space

### Description

The disk being filled on all nodes

### Alerts

* [OpenSearchDiskUsageAbove75%Alert](./alerts.md#opensearchdiskusageabove75alert)
* [OpenSearchDiskUsageAbove85%Alert](./alerts.md#opensearchdiskusageabove85alert)
* [OpenSearchDiskUsageAbove95%Alert](./alerts.md#opensearchdiskusageabove95alert)

### Stack trace

```text
org.opensearch.OpenSearchStatusException: OpenSearch exception [type=cluster_block_exception, reason=index [test-index] blocked by: [TOO_MANY_REQUESTS/12/disk usage exceeded flood-stage watermark, index has read-only-allow-delete block];]
```

### How to solve

If all data nodes are running low on disk space, more data nodes should be added to the cluster.

### Recommendations

Be sure that all indices have enough primary shards to be able to balance their data across all those nodes.
However, if only some nodes are running out of disk space, this is usually a sign that an index was initialized with too few shards.
If an index is composed of a few very large shards, it is hard for OpenSearch to distribute these shards across nodes in a balanced manner.

For more information, refer to [Disk Filled on All Nodes](scenarios/disk_filled_on_all_nodes.md).

## Lack of Resources

### Description

Some problems with the OpenSearch cluster can occur due to a lack of CPU, memory, and disk resources.

### Alerts

* [OpenSearchDiskUsageAbove75%Alert](./alerts.md#opensearchdiskusageabove75alert)
* [OpenSearchDiskUsageAbove85%Alert](./alerts.md#opensearchdiskusageabove85alert)
* [OpenSearchDiskUsageAbove95%Alert](./alerts.md#opensearchdiskusageabove95alert)

### Stack trace

Not applicable

### How to solve

Increase OpenSearch resources.

### Recommendations

For more information, refer to [Memory Limit](scenarios/memory_limit.md), [CPU Overload](scenarios/cpu_overload.md)
and [I/O Limit](scenarios/io_limit.md).

## OpenSearch Fails Down with CircuitBreakingException

### Description

OpenSearch includes a special circuit breaker that is intended to prevent `OutOfMemoryException`.
The circuit breaker estimates the memory requirements of a query by inspecting the fields involved.
It then checks to see whether loading the field data required would push the total field data size over the configured percentage of the heap.
If the estimated query size is larger than the limit, then the circuit breaker is tripped, and the query will be aborted and return an exception.

Both `GET` and `PUT` requests are failed.

The main reasons for this failure are as follows:

* Query tries to load more data than memory is currently available.
* Index is bigger than available heap.
* Continuous shard relocation due to the data nodes being out of space.

### Alerts

Not applicable

### Stack trace

```text
org.elasticsearch.common.breaker.CircuitBreakingException: [parent] Data too large, data for [<http_request>] would be larger than limit of [1453142835/1.3gb]
```

### How to solve

For more information, refer to [Memory Limit](scenarios/memory_limit.md) and [Disk Filled on All Nodes](scenarios/disk_filled_on_all_nodes.md).

### Recommendations

For more information on OpenSearch, refer to the official OpenSearch documentation: [https://aws.amazon.com/premiumsupport/knowledge-center/opensearch-circuit-breaker-exception].

## Data Files are Corrupted On Primary Shard

### Description

The data files are corrupted on primary shard.
Index has no replica shards, get queries return incomplete data, update queries fail, and some primary shards are in unassigned status with `CorruptIndexException`.

### Alerts

Not applicable

### Stack trace

```sh
curl -XGET http://localhost:9200/_cat/shards/cats?v&h=index,shard,state,docs,store,node,unassigned.reason
```

Possible output:

```text
    index shard state      node                  unassigned.reason unassigned.details
    cats  1     STARTED    opensearch-0
    cats  2     STARTED    opensearch-0
    cats  0     UNASSIGNED                       ALLOCATION_FAILED shard failure, reason [search execution corruption failure], failure FetchPhaseExecutionException[Fetch Failed [Failed to fetch doc id [7]]]; nested: CorruptIndexException[Corrupted: docID=7, docBase=0, chunkDocs=0, numDocs=8 (resource=MMapIndexInput(path="/usr/share/opensearch/data/nodes/0/indices/KLrt-04kTQWB_ZUUyCK9Hg/0/index/_0.cfs") [slice=_0.fdt])];
```

### How to solve

Reindexing can help to save remaining data and make index writable.
For more information, refer to the _Official OpenSearch Documentation_ [https://opensearch.org/docs/latest/opensearch/reindex-data].

### Recommendations

For more details and troubleshooting procedures, refer to [Data Files Corrupted on Primary Shard](scenarios/data_files_corrupted_on_primary_shard.md).

## Data Files are Corrupted On Replica Shard

### Description

The data files are corrupted on one or more replica shards corrupted, data files aren’t lost

### Alerts

Not applicable

### Stack trace

Not applicable

### How to solve

OpenSearch withstands all cases with corrupted replica shards and repairs itself without any data loss.

### Recommendations

Refer to [Data Files Corrupted on Replica Shard](scenarios/data_files_corrupted_on_replica_shard.md).

## Data Files are Corrupted On Entire Index

### Description

All data files of the index were corrupted, there is no way to get data from this index.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

Not applicable

### How to solve

The only solution is to restore this index from a backup, provided one exists.

### Recommendations

For more details and troubleshooting procedures,refer to [Entire Index Corrupted](scenarios/entire_index_corrupted.md).

## Translog Corrupted

### Description

To prevent data loss, each shard has a transaction log, or translog, associated with it. If a shard is failed, the most recent transactions can be replayed from the transaction log when the shard recovers.
In some cases (such as a bad drive or user error), the translog can become corrupted.
When this corruption is detected by OpenSearch due to mismatching checksums, OpenSearch will fail the shard and refuse to allocate that copy of the data to the node,
recovering from a replica if available.

If a translog was corrupted, the shards with a corrupted translog will have `TranslogCorruptedException` in `unassigned.details`.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

```sh
curl -XGET http://localhost:9200/_cat/shards?v&h=index,shard,prirep,state,docs,store,ip,node,unassigned.reason,unassigned.details
```

Example response:

```text
    index      shard prirep state      docs  store ip        node            unassigned.reason unassigned.details
    cats       0     p      STARTED       0   130b 10.1.3.3  opensearch-1
    cats       0     r      STARTED       1   130b 10.1.12.6 opensearch-0
    cats       0     r      UNASSIGNED                                       ALLOCATION_FAILED failed recovery, failure RecoveryFailedException[[cats][0]: Recovery failed from {opensearch-1}{8QnQuADIS0yvpPk74UAvig}{z4GpsVEWQCypHyzr0eNfhw}{10.1.3.3}{10.1.3.3:9300} into {opensearch-2}{du6xA4LESROG2KfnAh9OiQ}{HimMm6A3S-mblfr5PDFdeA}{10.1.13.5}{10.1.13.5:9300}]; nested: RemoteTransportException[[opensearch-1][10.1.3.3:9300][internal:index/shard/recovery/start_recovery]]; nested: RecoveryEngineException[Phase[2] phase2 failed]; nested: TranslogCorruptedException[operation size must be at least 4 but was: 0];
```

### How to solve

If `index.translog.durability` is set to `async`, fsync and commit in the background every sync\_interval.
In the event of a hardware failure, all acknowledged writes since the last automatic commit will be discarded.

When this corruption is detected by OpenSearch due to mismatching checksums, OpenSearch will fail the shard and refuse to allocate that copy of the data to the node,
recovering from a replica if available.

If there is no copy of the data from which OpenSearch can recover successfully, you may want to recover the data that is part of the shard at the cost of losing the data that is currently
contained in the translog. OpenSearch provides a command-line tool for this: `opensearch-translog`.

### Recommendations

Not applicable

## New Master Cannot Be Elected

### Description

The situation when a new master cannot be elected

### Alerts

Not applicable

### Stack trace

```text
2022-02-10T10:41:12,348][WARN ][o.e.c.c.ClusterFormationFailureHelper] [es-node-1] master not discovered or elected yet, an election requires at least 2 nodes with ids from [ti0MftEaQk2lV0VMglBfTA, RampKFimRgqlgb09m-ZapA, k0-c9tKzRIeKWgxBioADnA], have only discovered non-quorum [{es-node-1}{RampKFimRgqlgb09m-ZapA}{ok6IkBWXScOUofCKJKkMpw}{10.128.162.21}{10.128.162.21:9300}{cdfhilmrstw}]; discovery will continue using [172.28.162.22:9300, 172.28.162.23:9300] from hosts providers and [{es-node-1}{RampKFimRgqlgb09m-ZapA}{ok6IkBWXScOUofCKJKkMpw}{10.128.162.21}{10.128.162.21:9300}{cdfhilmrstw}] from last-known cluster state; node term 52, last-accepted version 12542592 in term 45
```

### How to solve

If you see that the count of master-eligible nodes is reduced to zero (i.e., all master-eligible nodes are shut down), you need to run failed master-eligible nodes,
so that OpenSearch can elect a new master.

### Recommendations

For more details and troubleshooting procedures,refer to [New Master Cannot Be Elected](scenarios/new_master_can_not_be_elected.md).

## Elected Master Is Crashed

### Description

The elected master is crashed.

### Alerts

Not applicable

### Stack trace

Not applicable

### How to solve

A troubleshooting procedure is not needed in cases when the leader node has crashed and all other nodes are still capable of communicating, because OpenSearch will handle this automatically.
The remaining nodes will detect the failure of the leader and initiate leader election.

### Recommendations

For more details and troubleshooting procedures,refer to [Elected Master Is Crashed](scenarios/elected_master_is_crashed.md).

## Problem During Replication

### Description

Data replication in OpenSearch is based on the primary-backup model. This model assumes a single authoritative copy of the data, called the primary.
All indexing operations first go to the primary, which is then in charge of replicating changes to active backup copies, called replica shards.
OpenSearch uses replica shards to provide failover capabilities, as well as to scale out reads.

### Alerts

* [OpenSearchReplicationDegradedAlert](./alerts.md#opensearchreplicationdegradedalert)
* [OpenSearchReplicationFailedAlert](./alerts.md#opensearchreplicationfailedalert)
* [OpenSearchReplicationTooHighLagAlert](./alerts.md#opensearchreplicationtoohighlagalert)
* [OpenSearchReplicationLeaderConnectionLostAlert](./alerts.md#opensearchreplicationleaderconnectionlostalert)

### Stack trace

```text
/go/pkg/mod/sigs.k8s.io/controller-runtime@v0.10.0/pkg/internal/controller/controller.go:227
2022-08-17T10:54:48.543Z        ERROR   controller.opensearchservice    Reconciler error        {"reconciler group": "netcracker.com", "reconciler kind": "OpenSearchService", "name": "opensearch", "namespace": "platform-opensearch", "error": "some replication indices are failed"}
```

### How to solve

When a major disaster strikes, there may be situations where only stale shard copies are available in the cluster.
OpenSearch will not automatically allocate such shard copies as primary shards, and the cluster will stay red.
In a case where all in-sync shard copies are gone for good, however, there is still a possibility for the cluster to revert to using stale copies,
but this requires manual intervention from the cluster administrator.

### Recommendations

For more details and troubleshooting procedures,refer to [Problem During Replication](scenarios/problem_during_replication.md).

## Primary Shard Is Down During User Request

### Description

Data can be lost if OpenSearch node is down during user request.
However, OpenSearch provides tools to prevent data loss, including a translog, or transaction log, which records every operation in OpenSearch as it happens.

### Alerts

Not applicable

### Stack trace

Not applicable

### How to solve

OpenSearch provides the capability to subdivide your index into multiple pieces called shards. When you create an index, you can simply define the number of shards that you want.
Each shard is in itself a fully-functional and independent "index" that can be hosted on any node in the cluster.

In a network or cloud environment where failures can be expected anytime, it is very useful and highly recommended having a failover mechanism in case a shard or node somehow goes offline or
disappears for whatever reason. Therefore, OpenSearch enables you to make one or more copies of your index’s shards into what are called replica shards, replicas for short.

### Recommendations

For more details and troubleshooting procedures,refer to [Primary Shard Is Down During User Request](scenarios/primary_shard_is_down_during_user_request.md).

## Network Connection Is Lost and Restored

### Description

The network connection after it was lost and restored.

### Alerts

Not applicable

### Stack trace

Not applicable

### How to solve

A troubleshooting procedure is not needed in cases when the network connection is temporarily disrupted between OpenSearch nodes, because such cases are handled by fault detection processes in
OpenSearch.

### Recommendations

For more details and troubleshooting procedures,refer to [Network Connection Is Lost and Restored](scenarios/network_connection_failure.md).

## Availability Zone Outage

### Description

The unexpected availability zone shutdown for any reason, which means the shutdown of several OpenSearch nodes.

### Alerts

Not applicable

### Stack

Not applicable

### How to solve

If free resources are available on other availability zones, then OpenSearch should be scaled up.

### Recommendations

For more details and troubleshooting procedures,refer to [Availability Zone Outage](scenarios/availability_zone_outage.md).

## Availability Zone Shutdown and Startup

### Description

This scenario is very similar to `Availability Zone Outage` with the exception if the case when shutdown and start are planned.

### Alerts

Not applicable

### Stack trace

Not applicable

### How to solve

1. If free resources are available on other availability zones, OpenSearch should be scaled up.
2. After restarting the availability zone, check that OpenSearch has the green status.

### Recommendations

For more details and troubleshooting procedures,refer to [Availability Zone Shutdown and Startup](scenarios/availability_zone_shutdown.md).

## Readiness Probe Failed

### Description

This error means the OpenSearch service did not have time to start for a given timeout. This may indicate a lack of resources
or problem with environment where OpenSearch has been deployed.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

```text
Readiness probe failed:
Back-off restarting failed container
```

### How to solve

This error can be solved by increasing the initial delay to check readiness of the service.

You can find this value in:

`OpenSearch StatefulSet` - `Actions` - `Edit YAML` - `readinessProbe.initialDelaySeconds:`

Try to increase this value twice.

Retry this action for all OpenSearch resources which pods have this error.

### Recommendations

Make sure you satisfy minimal HWE for you usage purposes, refer to [HWE](https://github.com/Netcracker/qubership-opensearch/blob/main/docs/public/installation.md#hwe)

## Liveness Probe Failed

### Description

This error means the OpenSearch service did not have time to ready for work for a given timeout. This may indicate a lack of resources
or problem with environment where OpenSearch has been deployed.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

```text
Liveness probe failed:
Back-off restarting failed container
```

### How to solve

This error can be solved by increasing the initial delay to check liveness of the service.

You can find this value in:

`OpenSearch StatefulSet` - `Actions` - `Edit YAML` - `livenessProbe.initialDelaySeconds:`

Try to increase this value twice.

Retry this action for all OpenSearch resources which pods have this error.

### Recommendations

Make sure you satisfy minimal HWE for you usage purposes, refer to [HWE](https://github.com/Netcracker/qubership-opensearch/blob/main/docs/public/installation.md#hwe)

## Max Virtual Memory Is Too Low

### Description

This error means the OpenSearch does not have enough virtual memory to start.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

```text
ERROR: [1] bootstrap checks failed
[1]: max virtual memory areas vm.max_map_count [65530] is too low, increase to at least [262144]
```

### How to solve

To resolve it you need execute the following command on all Kubernetes/OpenShift nodes, where OpenSearch is running:

```sh
sysctl -w vm.max_map_count=262144
```

### Recommendations

Not applicable

## Container Failed with Error: container has runAsNonRoot and image will run as root

### Description

The Operator is deployed successfully and operator logs do not contain errors, but OpenSearch Monitoring, OpenSearch Curator and/or DBaaS OpenSearch adapter pods fail.

OpenSearch Monitoring, OpenSearch Curator and DBaaS OpenSearch adapter do not have special user to run processes, so default (`root`) user is used.
If you miss the `securityContext` parameter in the pod configuration and `Pod Security Policy` is enabled, the default `securityContext` for pod is taken from `Pod Security Policy`.

If the `Pod Security Policy` is configured as follows then the error mentioned above occurs:

```yaml
runAsUser:
   # Require the container to run without root privileges.
   rule: 'MustRunAsNonRoot'
```

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

```text
Error: container has runAsNonRoot and image will run as root
```

### How to solve

Specify the correct `securityContext` in the configuration of the appropriate pod during installation.
For example, for OpenSearch Monitoring, OpenSearch Curator and DBaaS OpenSearch adapter you should specify the following parameter:

```yaml
securityContext:
   runAsUser: 1000
```

### Recommendations

Use appropriate security configurations.

## CRD Creation Failed on OpenShift 3.11

### Description

If Helm deployment or manual application of CRD failed with the CustomResourceDefinition is invalid error.
It depicts that the Kubernetes version is 1.11 (or less) and it is not compatible with the new format of CRD.

### Alerts

Not applicable

### Stack trace

```text
The CustomResourceDefinition "opensearchservices.netcracker.com" is invalid: spec.validation.openAPIV3Schema: Invalid value:....
: must only have "properties", "required" or "description" at the root if the status subresource is enabled
```

### How to solve

To fix the issue, you need to find the following section in the CRD (`config/crd/old/netcracker.com_opensearchservices.yaml`):

```yaml
#Comment it if you deploy to Kubernetes 1.11 (e.g. OpenShift 3.11)
type: object
```

Comment or delete row `type: object`, and then apply the CRD manually.

### Recommendations

For more information, refer to github.com/jetstack/cert-manager/issues/2200/ 

**Note**: You need to disable CRD creation during installation in case of such errors.

## Operator Fails with Unauthorized Code on OpenSearch Readiness Check

### Description

After change of OpenSearch credentials in operator logs you see the unauthorized error.

During OpenSearch credentials change there was a problem to update the `opensearch-secret-old` secret in Kubernetes.
It means that credentials are updated in OpenSearch, but secret used by operator is not actual.

### Alerts

Not applicable

### Stack trace

```text
29T11:14:36.569Z ERROR controller.opensearchservice Reconciler error {"reconciler group": "netcracker.com", "reconciler kind": "OpenSearchService", "name": "opensearch", "namespace": "opensearch-security", "error": "OpenSearch is not ready yet! Status code - [401]."}
sigs.k8s.io/controller-runtime/pkg/internal/controller.(*Controller).Start.func2.2
 /go/pkg/mod/sigs.k8s.io/controller-runtime@v0.10.0/pkg/internal/controller/controller.go:227
```

### How to solve

Actualize the `opensearch-secret-old` secret manually by specifying the credentials from the `opensearch-secret` secret.

### Recommendations

Not applicable

## OpenSearch Does Not Start with "Not yet initialized" Error

### Description

This error means the OpenSearch hasn't been properly initialized or configured.

### Alerts

Not applicable

### Stack trace

```text
[ERROR][o.o.s.a.BackendRegistry  ] [opensearch-2] Not yet initialized (you may need to run securityadmin)
```

### How to solve

Restart OpenSearch pods if the error persists for more than 5 minutes after running all pods. This error is normal during the OpenSearch cluster initialization phase.

### Recommendations

Not applicable

## OpenSearch Starts Failing With TLS Certificate Error

### Description

At a certain point, OpenSearch stops working with a white screen `Not yet initialized`.
OpenSearch uses internal TLS certificates for node-to-node communications. For that connection OpenSearch uses self-signed certificates as they are not shared anywhere.
In the several versions of OpenSearch that certificate was generated with only one year duration, after that it starts failing.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

```text
[2024-02-12T14:23:07,448][WARN ][o.o.t.OutboundHandler    ] [opensearch-data-0] send message failed [channel: Netty4TcpChannel{localAddress=/10.129.21.8:57368, remoteAddress=10.129.133.71/10.129.133.71:9300}]
javax.net.ssl.SSLHandshakeException: PKIX path validation failed: java.security.cert.CertPathValidatorException: validity check failed
    at sun.security.ssl.Alert.createSSLException(Alert.java:131) ~[?:?]
     ... 30 more
...
Caused by: sun.security.validator.ValidatorException: PKIX path validation failed: java.security.cert.CertPathValidatorException: validity check failed
    at sun.security.validator.PKIXValidator.doValidate(PKIXValidator.java:369) ~[?:?]
    ... 30 more
Caused by: java.security.cert.CertPathValidatorException: validity check failed
    at sun.security.provider.certpath.PKIXMasterCertPathValidator.validate(PKIXMasterCertPathValidator.java:135) ~[?:?]
    ... 30 more
Caused by: java.security.cert.CertificateExpiredException: NotAfter: Thu Jan 18 12:41:27 GMT 2024
    at sun.security.x509.CertificateValidity.valid(CertificateValidity.java:277) ~[?:?]
    at sun.security.x509.X509CertImpl.checkValidity(X509CertImpl.java:675) ~[?:?]
...
    at sun.security.ssl.CertificateMessage$T13CertificateConsumer.checkServerCerts(CertificateMessage.java:1335) ~[?:?]
```

### How to solve

The solution is to re-generate internal TLS certificates with long-lived duration.

If upgrade is not possible and manual fix is required, please follow steps:

1. Manually remove secrets "opensearch-admin-certs" and "opensearch-transport-certs"
   (and "opensearch-rest-certs" if presented) from the OpenSearch namespace.
2. Edit the template of [opensearch-tls-reinit.yaml](https://github.com/Netcracker/qubership-opensearch/blob/main/docs/data/opensearch-tls-reinit.yaml) resources and specify corresponding
   namespace and OpenSearch docker image (you can take it from working pods) if required.
3. Apply result template with command `kubectl apply -f opensearch-tls-reinit.yaml` to the namespace with OpenSearch.
4. Wait until Job execution. There should be `'admin' certificates are generated` output inside.
5. Restart OpenSearch pods.
6. Remove created Job with the command `kubectl delete -f opensearch-tls-reinit.yaml` from the namespace with OpenSearch.
   **Solution**:

### Recommendations

This problem can be beforehand diagnosed with executing the following command that displays expiration time of current certificate:

```text
openssl x509 -enddate -noout -in /usr/share/opensearch/config/transport-crt.pem
```

Pay attention, this problem and provided solutions below are applicable only for disabled TLS deployment (`global.tls.enabled: false`), when only internal connections are under TLS. 
Otherwise, you have to regenerate TLS certificates with specified way (`CertManager` or manual certificates).

## OpenSearch Clients Fail with Authentication Error

### Description

DBaaS created users cannot log in to OpenSearch and fails with authentication error.

DBaaS user was not correctly created on the OpenSearch side while DBaaS thought it was.
To check the real state of OpenSearch users you can reach the endpoint `{opensearch_host}/_plugins/_security/api/internalusers/`
with OpenSearch admin credentials and check the necessary DBaaS service user there.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

```text
Request action failed: Unexpected response status for RequestActionHandler.RequestDescription(method=POST, protocol=null, targetService=lead-management-core-service-v1, url=/salesManagement/v1/salesLead/start-reindex, headers=null, expectedResponseStatuses=[200], useUserToken=false, doNotAddCloudCoreTenantHeader=false, traceLogEnabled=false) request. Status:'500', but expected:'[200]'. Response = RestClientResponseEntity(responseBody={errors=[\{status=500, code=LMS-0001, reason=Authorization to Opensearch has been failed. Check credentials, message=Unexpected business error, extra={requestId=1721036300000.0.3662180000000}}]}, httpStatus=500, headers={})
```

### How to solve

  To resolve desynchronization of DBaaS database and OpenSearch users storage you can use the following DBaaS restore API:

```bash
curl -u {dbaas_user}:{dbaas_password} -XPOST -H "Accept:application/json" -H  "Content-Type:application/json" http://dbaas-aggregator.dbaas:8080/api/v3/dbaas/internal/physical_databases/users/restore-password -d '
{
    "physicalDbId": "{OPENSEARCH-NAMESPACE}",
    "type": "opensearch",
    "settings": {}
}'
```

Then wait some time until users being synchronized.

### Recommendations

There can be a lot of causes of that desynchronization, and you need to contact support with your case and provide logs from DBaaS Adapter.

## DBaaS Adapter.DBaaS Adapter Status Is Down/Warning

### Description

DBaaS Adapter is not alive.

### Alerts

* [OpenSearchDBaaS](./alerts.md#opensearchdbaasisdownalert)
* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

Not applicable

### How to solve

Make sure that OpenSearch is in `Green` state and works correctly.

### Recommendations

Not applicable

## DBaaS Adapter.DBaaS Adapter Status Is Problem

### Description

DBaaS adapter is in `problem` state.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

Not applicable

### How to solve

* DBaaS Adapter cannot be registered in DBaaS Aggregator.

**Note:** This branch applies to legacy self-registration only. When the `PhysicalDatabase` CRD is available and
declarative registration is used, DBaaS Operator performs the registration, the adapter reports `dbaasAggregatorHealth`
as `OK`, and registration problems are reported on the `PhysicalDatabase` custom resource. For details, see
[Declarative DBaaS Registration Issues](#declarative-dbaas-registration-issues).

To ensure this is the case, check the endpoint `<dbaas-opensearch-adapter-route>/health`.
The following output indicates that there is a problem with registration in DBaaS Aggregator:

```json
{"status":"PROBLEM","elasticCluster":{"status":"UP"},"physicalDatabaseRegistration":{"status":"PROBLEM"}}
```

You need to check that DBaaS Aggregator is alive and correct parameters are specified in DBaaS Adapter configuration to connect to DBaaS Aggregator.
Check DBaaS Adapter logs for more information about the problem with the DBaaS Aggregator registration.

* OpenSearch is not accessible by DBaaS Adapter.

To ensure this is the case, check the endpoint `<dbaas-opensearch-adapter-route>/health`.
The following output indicates that there is a problem with access to OpenSearch:

```json
{"status":"PROBLEM","elasticCluster":{"status":"PROBLEM"},"physicalDatabaseRegistration":{"status":"UP"}}
```

### Recommendations

You need to check that OpenSearch is alive and correct address and credentials are specified in DBaaS Adapter configuration to connect to OpenSearch.
Check DBaaS Adapter logs for more information about the problem with OpenSearch.

## OpenSearch Disaster Recovery Health Has Status "DEGRADED"

### Description

| Problem                                    | Severity | Possible Reason                                                                                                                                              |
|--------------------------------------------|----------|--------------------------------------------------------------------------------------------------------------------------------------------------------------|
| OpenSearch DR health has `DEGRADED` status | Average  | Replication between `active` and `standby` sides has unhealthy indices or failed replications. The possible root cause is a locked index on the active side. |

### Alerts

* [OpenSearchDBaaS](./alerts.md#opensearchdbaasisdownalert)

### Stack trace

Not applicable

### How to solve

Navigate to the OpenSearch console on `standby` side and run the following command:

   ```bash
   curl -u <username>:<password> -XGET http://opensearch.<opensearch_namespace>:9200/_cat/indices?h=index,health&v
   ```

   where:

   * `<username>:<password>` are the credentials to OpenSearch.
   * `<opensearch_namespace>` is the namespace where `standby` side of OpenSearch is located. For example, `opensearch-service`.

   The result can be as follows:

   ```text
   health status index                  uuid                   pri rep docs.count docs.deleted store.size pri.store.size
   green  open   test_index_new         waIH2YgMRCaasksr28YkJg   5   1        198            0      1.3mb        672.3kb
   green  open   ha_test                wf2g8XAWT9SO31Q7L0DoBA   1   1    1772737           30    102.4mb         35.5mb
   green  open   test_index_1           WdE0LZzYR7e5Bl3WuoIj6A   5   1       1000            0      6.1mb            3mb
   green  open   test_index_new_one     rH0dn00iRh27hBmbC0tUog   5   1        200            0      1.3mb        693.9kb
   green  open   .opendistro_security   T6DvSm51R8eZc5IBpSGFcg   1   2          9            0    126.2kb           42kb
   green  open   .tasks                 bkWLpwKSRNe9YnVBecRRbA   1   1         19            0       38kb           19kb
   green  open   test_index_new_1       AXO1xAibTRa5f--S83B3oA   5   1        800            0      4.9mb          2.4mb
   green  open   test_index_new_one_1   MYVWZcsTT4KkJs8XBPGTvg   5   1        800            0      4.8mb          2.4mb
   green  open   test_index             tkKQhOZET6q0Fu4kMReO1Q   5   1        200            0      1.3mb          698kb
   ```

  Make sure that all indices required for replication have `green` health status.

Navigate to the OpenSearch console on `standby` side and execute the following:

   ```bash
   curl -u username:password http://opensearch.<opensearch_namespace>:9200/_plugins/_replication/autofollow_stats
   ```

   where `opensearch.<opensearch_namespace>` are service name and namespace for OpenSearch on the `standby` side.

   The result can be as follows:

   ```json
   {
       "num_success_start_replication": 2,
       "num_failed_start_replication": 1,
       "num_failed_leader_calls": 0,
       "failed_indices": ["test_topic"],
       "autofollow_stats": [
           {
               "name": "dr-replication",
               "pattern": "*",
               "num_success_start_replication": 3,
               "num_failed_start_replication": 0,
               "num_failed_leader_calls": 0,
               "failed_indices": ["test_topic"]
           }
       ]
   }
   ```

   Recognize the list of `failed_indices`.

For each index from the previous step do the following:

   1. Navigate to the OpenSearch console on the `active` side and try to stop replication for the index:

      ```bash
      curl -u <username>:<password> -XPOST http://opensearch.<opensearch_namespace>:9200/_plugins/_replication/<index_name>/_stop -H 'Content-Type: application/json' -d'{}'
      ```

      where:
      * `<username>:<password>` are the credentials to OpenSearch.
      * `opensearch.<opensearch_namespace>` are service name and namespace for OpenSearch on the active side.
      * `<index_name>` is the name of failed index. For example, `test_topic`.

      This is an asynchronous operation and expected response is the following:

      ```json
      {"acknowledged": true}
      ```

   2. If on the previous step you have got the following response:

      ```json
      {"error":{"root_cause":[{"type":"illegal_argument_exception","reason":"No replication in progress for index:test_topic"}],"type":"illegal_argument_exception","reason":"No replication in progress for index:test_topic"},"status":400}
      ```

      The replication is not run on the `active` side for the specified failed `test_topic` index.
      Then you need to go to the `standby` side of OpenSearch cluster and check the status of replication for above index:

      ```bash
      curl -u <username>:<password> -XGET http://opensearch.<opensearch_namespace>:9200/_plugins/_replication/<index_name>/_status?pretty
      ```

      Where:
      * `<username>:<password>` are the credentials to OpenSearch.
      * `<opensearch_namespace>` is the namespace where `standby` side of OpenSearch is located. For example, `opensearch-service`.
      * `<index_name>` is the name of failed index. For example, `test_topic`.

   3. If `status` of index replication on `standby` side is `FAILED`, you have to stop corresponding replication with the following command:

      ```bash
      curl -u <username>:<password> -XPOST  http://opensearch.<opensearch_namespace>:9200/_plugins/_replication/<index_name>/_stop -H 'Content-Type: application/json' -d'{}'
      ```

      Where:
      * `<username>:<password>` are the credentials to OpenSearch.
      * `<opensearch_namespace>` is the namespace where `standby` side of OpenSearch is located. For example, `opensearch-service`.
      * `<index_name>` is the name of failed index. For example, `test_topic`.

For `standby` side switch OpenSearch cluster to the `active` side and return to the `standby` one. This action should restart replication properly.

### Recommendations

Not applicable

## ResourceAlreadyExistsException: task with ID {replication:index:test_index} already exist

### Description

| Problem                                           | Severity | Possible Reason                                                                                     |
|---------------------------------------------------|----------|-----------------------------------------------------------------------------------------------------|
| Indices are not replicated to the `standby` side. | Average  | OpenSearch data is corrupted: previous replication tasks for indices were cached in metadata files. |

OpenSearch disaster recovery health has `DEGRADED` status and indices are not replicated.

### Alerts

Not applicable

### Stack trace

```text
[2023-05-18T12:03:27,684][WARN ][o.o.r.t.a.AutoFollowTask ] [opensearch-0][leader-cluster] Failed to start replication for leader-cluster:test_index -> test_index.
org.opensearch.ResourceAlreadyExistsException: task with id {replication:index:test_index} already exist
    at org.opensearch.persistent.PersistentTasksClusterService$1.execute(PersistentTasksClusterService.java:135) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.cluster.ClusterStateUpdateTask.execute(ClusterStateUpdateTask.java:63) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.cluster.service.MasterService.executeTasks(MasterService.java:804) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.cluster.service.MasterService.calculateTaskOutputs(MasterService.java:378) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.cluster.service.MasterService.runTasks(MasterService.java:249) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.cluster.service.MasterService.access$000(MasterService.java:86) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.cluster.service.MasterService$Batcher.run(MasterService.java:173) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.cluster.service.TaskBatcher.runIfNotProcessed(TaskBatcher.java:174) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.cluster.service.TaskBatcher$BatchedTask.run(TaskBatcher.java:212) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.common.util.concurrent.ThreadContext$ContextPreservingRunnable.run(ThreadContext.java:733) [opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.common.util.concurrent.PrioritizedOpenSearchThreadPoolExecutor$TieBreakingPrioritizedRunnable.runAndClean(PrioritizedOpenSearchThreadPoolExecutor.java:275) ~[opensearch-1.3.7.jar:1.3.7]
    at org.opensearch.common.util.concurrent.PrioritizedOpenSearchThreadPoolExecutor$TieBreakingPrioritizedRunnable.run(PrioritizedOpenSearchThreadPoolExecutor.java:238) ~[opensearch-1.3.7.jar:1.3.7]
    at java.util.concurrent.ThreadPoolExecutor.runWorker(ThreadPoolExecutor.java:1128) [?:?]
    at java.util.concurrent.ThreadPoolExecutor$Worker.run(ThreadPoolExecutor.java:628) [?:?]
    at java.lang.Thread.run(Thread.java:829) [?:?]
```

### How to solve

1. Scale down all pods related to OpenSearch (`master`, `data`, `ingest`, `arbiter`) on the `standby` side.
2. Clear the OpenSearch data on the `standby` side in one of the following ways:
   * Remove OpenSearch persistent volumes.
   * Clear persistent volumes manually.
3. Scale up all pods related to OpenSearch (`master`, `data`, `ingest`, `arbiter`) on the `standby` side.

**Note**: It is safe as you need to perform these steps on the `standby` side. All the data is replicated from the `active` side once the replication process has started successfully.

For more information about this issue, refer to [https://github.com/opensearch-project/cross-cluster-replication/issues/840](https://github.com/opensearch-project/cross-cluster-replication/issues/840).

### Recommendations

Not applicable

## Index Is Not Replicated To Standby Side Without Any Errors

### Description

| Problem                                           | Severity | Possible Reason                                                                                                                      |
|---------------------------------------------------|----------|--------------------------------------------------------------------------------------------------------------------------------------|
| Index changes stopped replicating to standby side | Average  | Problem index was removed and created again on active side during replication and standby OpenSearch marked replication as `paused`. |

### Alerts

* [OpenSearchReplicationFailedAlert](./alerts.md#opensearchreplicationfailedalert)

### Stack trace

Not applicable

### How to solve

1. Navigate to the OpenSearch console on `standby` side and run the following command:

      ```bash
      curl -u <username>:<password> -XGET http://opensearch.<opensearch_namespace>:9200/_plugins/_replication/<index_name>/_status?pretty
      ```

   Where:
   * `<username>:<password>` are the credentials to OpenSearch.
   * `<opensearch_namespace>` is the namespace where `standby` side of OpenSearch is located. For example, `opensearch-service`.
   * `<index_name>` is the name of missed index. For example, `test_topic`.

   The following response makes it clear that index was removed in active side:

   ```json
   {"status":"PAUSED","reason":"AutoPaused: [[haindex2][0] - org.opensearch.index.IndexNotFoundException - \"no such index [haindex2]\"], ","leader_alias":"leader-cluster","leader_index":"haindex2","follower_index":"haindex2"}
   ```

2. To run the replication again, you can remove presented index on standby side:

   ```bash
   curl -u <username>:<password> -XDELETE http://opensearch.<opensearch_namespace>:9200/<index_name>
   ```

   Where:
   * `<username>:<password>` are the credentials to OpenSearch.
   * `<opensearch_namespace>` is the namespace where `standby` side of OpenSearch is located. For example, `opensearch-service`.
   * `<index_name>` is the name of missed index. For example, `test_topic`.

   Then wait some time for `autofollow` process run replication again.

### Recommendations

This option cleans all index data presented on the standby side. Make sure to remove this and check whether OpenSearch on the active side has correct changes.

## No permissions after change password

### Description

| Problem                                                                                | Severity | Possible Reason                        |
|----------------------------------------------------------------------------------------|----------|----------------------------------------|
| After change password, opensearch send error about: no permissions for <any requests>  | Average  | Problem appears due to incorrect roles |

### Alerts

Not applicable

### Stack trace

```text
curl -XGET localhost:9200/_cluster/health -u {user}:{pass} --insecure
{"error":{"root_cause":[

{"type":"security_exception","reason":"no permissions for [cluster:monitor/health] and User [name=basic, backend_roles=[replication_leader_role], requestedTenant=null]"}
],"type":"security_exception","reason":"no permissions for [cluster:monitor/health] and User [name=basic, backend_roles=[replication_leader_role], requestedTenant=null]"},"status":403}
```

### How to solve

Send this 2 requests  in OpenSearch pod:

1:

```text
   curl -X PATCH "https://opensearch:9200/_plugins/_security/api/rolesmapping" \
   -H "Content-Type: application/json" \
   --key config/admin-key.pem \
   --cert config/admin-crt.pem \
   --cacert config/admin-root-ca.pem \
   -d '[
   {
      "op": "add",
      "path": "/all_access",
      "value": {
         "backend_roles": [
            "admin"
         ]
      }
   }
   ]'
```

2:

```text
curl -X PATCH "https://opensearch:9200/_plugins/_security/api/internalusers/<username>" \
-H "Content-Type: application/json" \
--key config/admin-key.pem \
--cert config/admin-crt.pem \
--cacert config/admin-root-ca.pem \
-d '[
{
   "op": "replace",
   "path": "/opendistro_security_roles",
   "value": []
}
]
'
```

### Recommendations

When command finished, you can check health 

```text
url --user basic:basic -XGET localhost:9200 
```

If after command, you have problem with health yet, check opendistro_roles with this request, opendistro_roles should be empty:

```text
    curl -XGET "https://localhost:9200/_plugins/_security/api/internalusers/<username>"
```

And check mapping_roles with this request: 

```text
    curl -XGET "https://localhost:9200/_plugins/_security/api/rolesmapping/all_access"
```

In response, mapping roles should have a "backend_roles": ["admin"]

## Database Cannot be Created Due to Prefix Intersection

### Description

| Problem                                               | Severity | Possible Reason                                    |
|-------------------------------------------------------|----------|----------------------------------------------------|
| Database Cannot be Created Due to Prefix Intersection | High     | Problem appears due to incorrect resource prefixes |
 
In logs the following error:

```text
[2025-07-15T20:21:38.093] [INFO] [request_id=921ce162-] Creating new database for requests, dbName: '', username: '', metadata: 'map[classifier:map[]', settings: '{ResourcePrefix:true CreateOnly:[user] IndexSettings:<nil>}'
[2025-07-15T20:21:38.093] [INFO] [request_id=921ce162] Checking user prefix uniqueness during restoration with renaming
[2025-07-15T20:21:38.139] [ERROR] [request_id=921ce162] provided prefix already exists or a part of another prefix: namespace-microservice
[2025-07-15T20:21:38.139] [ERROR] [request_id=921ce162] Failed to create database
```

This issue means that you're trying to create a database with a prefix that either already exists or overlaps with existing prefixes.

For example, if you already have databases with prefixes like `{namespace}`, then you cannot register a new database with the prefix `{namespace}-{microservice}`, 
as this would cause security issues and potential access leakage.

### Alerts

Not applicable

### How to solve

1. Ensure each product/project uses a unique database prefix. The prefix should not be just the namespace.
   This is configured via:
   `quarkus.dbaas.opensearch.api.service.prefix-config.prefix`
2. Identify the conflicting database in DBaaS (usually one using the namespace as a prefix).
   Remove this database using the DBaaS API.
   Then reinstall the application with the corrected prefix.

**Note:** For emergency cases the prefix intersection unique validation can be disabled. You need to redeploy opensearch-service with parameter `dbaasAdapter.prefixUniqueEnabled: false`.

## Indices migration issue

### Description

| Problem                                               | Severity | Possible Reason                                    |
|-------------------------------------------------------|----------|----------------------------------------------------|
| Automatic indices migration job have failed during upgrade | High     | There are variety of fail reasons |
 
In installation job logs the following error:

```text
*job opensearch-migration-1x failed: BackoffLimitExceeded
```

Or, for ArgoCD, you'll see following:

```text
Job/opensearch-migration-1x; Hook: PreSync; Phase: Failed
Sync Message: Job has reached the specified backoff limit
```

This issue means that opensearch indices migration have failed, you need to check migration job logs.

### Alerts

* [OpenSearchLegacyIndicesDetectedAlert](./alerts.md#opensearchlegacyindicesdetectedalert)

### How to solve

If the migration Job fails, check the Job pod logs for the exact error. For example:  
  `kubectl logs -n <namespace> job/<release-name>-migration-1x` (or the failing pod name). The logs contain the migration_tool output and point to which step failed.

## Maximum Shards Open Limit Reached

### Description

This error means the cluster has reached the maximum allowed number of open shards. OpenSearch calculates this limit as `cluster.max_shards_per_node * number_of_non_frozen_data_nodes`. 
Closed indexes do not count towards this limit. 
When the limit is reached, OpenSearch rejects operations that need additional shards, so components like OpenSearch Dashboards may fail if they need to create or update internal indices.

### Alerts

* [OpenSearchIsDownAlert](./alerts.md#opensearchisdownalert)

### Stack trace

```text
Validation Failed: 1: this action would add [N] total shards, but this cluster currently has [X]/[Y] maximum shards open;
```

### How to solve

Check the current configured limit:

```sh
curl -k -u <admin_user>:<admin_password> \
  http://localhost:9200/_cluster/settings?include_defaults=true&flat_settings=true
```

Free shards by deleting unused indexes:

```sh
curl -k -u <admin_user>:<admin_password> \
  -XDELETE http://localhost:9200/<index_name>
```

Or close unused indexes if you do not want to delete them immediately:

```sh
curl -k -u <admin_user>:<admin_password> \
  -XPOST http://localhost:9200/<index_name>/_close
```

If an immediate workaround is required, increase the cluster shard limit:

```sh
curl -k -u <admin_user>:<admin_password> \
  -XPUT http://localhost:9200/_cluster/settings \
  -H 'Content-Type: application/json' \
  -d '{
    "persistent": {
      "cluster.max_shards_per_node": 1500
    }
  }'
```

OpenSearch supports updating cluster settings through `PUT _cluster/settings`, deleting indexes through `DELETE /<index-name>`, and closing indexes through `POST /<index>/_close`.

### Recommendations

At installation or upgrade time, prevent this issue by keeping shard count under control and by sizing the cluster correctly. 
If `opensearch.data.dedicatedPod.enabled: false`, master nodes also act as data nodes, so increase `opensearch.master.replicas`. 
If dedicated data pods are enabled, increase `opensearch.data.dedicatedPod.replicas`. 
Also keep index settings reasonable for new indexes: `index.number_of_shards` defaults to 1, while `index.number_of_replicas` defaults to 1, so unnecessary shard and replica growth should be avoided. 
If really required, OpenSearch settings can also be provided through `opensearch.config` during installation.

## Upgrade Failed Due to Pre-Deploy Migration Hook

### Description

During an OpenSearch Service upgrade (especially from 2.x to 3.x), the Helm pre-deploy hook job `opensearch-migration-1x` may fail with a `BackoffLimitExceeded` error. 
This job is a Kubernetes Job that runs as a `pre-install`/`pre-upgrade` Helm hook and performs index migration for indices originally created on OpenSearch 1.x. 
If the cluster contains such indices, they must be reindexed before the upgrade to 3.x can proceed. When this migration fails, the entire Helm upgrade is blocked.

In **ArgoCD** deployments, this appears as a failed PreSync hook:

```text
- Job/opensearch-migration-1x; Hook: PreSync; Phase: Failed
    Sync Message: Job has reached the specified backoff limit
```

In **Helm** output, the error looks like:

```text
Error: UPGRADE FAILED: pre-upgrade hooks failed: 1 error occurred:
    * job opensearch-migration-1x failed: BackoffLimitExceeded
```

### Stack trace

```text
Error: UPGRADE FAILED: pre-upgrade hooks failed: 1 error occurred:
    * job opensearch-migration-1x failed: BackoffLimitExceeded
```

### How to solve

1. **Check the migration Job logs** to find the root cause of the failure:

    ```sh
    kubectl logs -n <namespace> job/opensearch-migration-1x
    ```

    If the pod has already been cleaned up, look for the pod by label:

    ```sh
    kubectl get pods -n <namespace> -l component=migration
    kubectl logs -n <namespace> <migration-pod-name>
    ```

2. **Common failure reasons:**
    - The cluster contains indices created on OpenSearch 1.x that block the upgrade to 3.x. 
      The migrator attempts to reindex them but may fail due to insufficient resources, connectivity issues, or incompatible index settings.
    - OpenSearch is not reachable from the migration pod (network or TLS issues).
    - Insufficient permissions or missing secrets.

3. **After identifying and resolving the issue**, retry the upgrade. If using ArgoCD, trigger a new sync. If using Helm directly, re-run the `helm upgrade` command.

4. For detailed information about the index migration process, including how to run the migrator manually in dry-run mode,
   refer to the [Indices Migration](https://github.com/Netcracker/qubership-opensearch/blob/main/docs/public/indices-migration.md) documentation.

### Recommendations

Before upgrading OpenSearch from 2.x to 3.x, run the migration tool in **dry-run mode** to identify any 1.x indices that would block the upgrade. 
Review the dry-run output and plan the migration during a maintenance window.
See the [Indices Migration](https://github.com/Netcracker/qubership-opensearch/blob/main/docs/public/indices-migration.md) guide for the full procedure.

## Declarative DBaaS Registration Issues

### Description

This section applies when the `PhysicalDatabase` CRD (`dbaas.netcracker.com/v1`) is available in the cluster and
the DBaaS adapter is enabled (`DBAAS_ENABLED` when `global.cloudIntegrationEnabled` is `true`, otherwise
`dbaasAdapter.enabled`). In this mode DBaaS Operator registers the physical database using the `<release>-physical-db` `PhysicalDatabase` custom resource, and the OpenSearch DBaaS adapter
does not register itself. The adapter exposes the authenticated `GET /api/v2/adapter/physical_database` descriptor
endpoint for DBaaS Operator.

The problems below are reported by the deployer or ArgoCD as the health of the `PhysicalDatabase` custom resource, for
example `PhysicalDatabase/<release>-physical-db; Health: Degraded`. The DBaaS adapter `/health` endpoint does not show
them: in declarative mode the adapter reports `dbaasAggregatorHealth` as `OK` even when the physical database is not
registered yet.

For the declarative registration setup, see
[Declarative Physical Database Registration](https://github.com/Netcracker/qubership-opensearch/blob/main/docs/public/installation.md#declarative-physical-database-registration).

In the commands below, `<release>` is the Helm release name, `<name>` is the release full name (by default, the release
name) and `<operator-namespace>` is the namespace where DBaaS Operator is installed.

### Alerts

Not applicable. The problem is reported by the deployer or ArgoCD, not by a Prometheus alert.

### Stack trace

The following Helm error indicates an invalid `API_DBAAS_ADDRESS`:

```text
API_DBAAS_ADDRESS "<value>" is not a valid aggregator address. Set it to http://<aggregator>.<namespace>:<port> or set dbaasAdapter.declarativeRegistration.operatorNamespace.
```

The following deployer or ArgoCD message indicates that DBaaS Operator cannot read the adapter credentials:

```text
get Secret "dbaas-opensearch-adapter-secret": secrets "dbaas-opensearch-adapter-secret" is forbidden:
User "system:serviceaccount:dbaas:dbaas-operator" cannot get resource "secrets" in API group "" in the namespace "opensearch":
RBAC: clusterrole.rbac.authorization.k8s.io "dbaas-operator" not found
```

The following `PhysicalDatabase` health message indicates that the adapter is not reachable:

```text
Get "http://dbaas-opensearch-adapter.opensearch:8080/api/v2/adapter/physical_database": dial tcp <ip>:8080: connect: connection refused
```

The following `PhysicalDatabase` health message indicates inconsistent DBaaS Aggregator state:

```text
JDBC exception executing SQL [ERROR: current transaction is aborted, commands ignored until end of transaction block]
```

A `PhysicalDatabase` resource that was processed and failed has the following status:

```yaml
status:
  conditions:
    - type: Ready
      status: "False"
      reason: AdapterError
    - type: Stalled
      status: "False"
      reason: AdapterError
      message: Transient error — the controller will retry automatically.
  phase: BackingOff
```

### How to solve

**1. The `PhysicalDatabase` CRD is absent**

Check the CRD and the rendered custom resource:

```sh
kubectl api-resources --api-group=dbaas.netcracker.com
kubectl -n <namespace> get physicaldatabase <release>-physical-db
```

If `physicaldatabases` is not listed, install the DBaaS CRD and DBaaS Operator. If the CRD is listed but the custom
resource is absent, the chart was rendered before the CRD was installed: re-run `helm upgrade` (or refresh and re-sync
the ArgoCD application). Verify that the DBaaS adapter is enabled (`DBAAS_ENABLED` when `global.cloudIntegrationEnabled`
is `true`, otherwise `dbaasAdapter.enabled`) and that the adapter deployment has
`DBAAS_DECLARATIVE_REGISTRATION_ENABLED=true`.

If the CRD is absent during Helm rendering, the adapter falls back to legacy self-registration. That path is active only
when `dbaasAdapter.registrationEnabled: true`; in this case the physical database is registered directly in DBaaS
Aggregator and no `PhysicalDatabase` custom resource is created.

**2. `API_DBAAS_ADDRESS` is invalid**

Helm fails to render the release with `API_DBAAS_ADDRESS "<value>" is not a valid aggregator address` when the address
is empty or has no dot, for example `dbaas-aggregator:8080`.

The chart takes the DBaaS Operator namespace from everything after the first dot of the host name. Other unsuitable
values do not fail the rendering but produce a wrong namespace, see step 3. For example, `http://dbaas-aggregator.dbaas.svc:8080` gives `dbaas.svc` and `http://10.0.0.5:8080` gives `0.0.5`.

Set `API_DBAAS_ADDRESS` to `<protocol>://<aggregator>.<namespace>:<port>`, for example
`http://dbaas-aggregator.dbaas:8080`, or set the namespace explicitly:

```yaml
dbaasAdapter:
  declarativeRegistration:
    operatorNamespace: dbaas
```

The explicit parameter is required when `API_DBAAS_ADDRESS` is not set, for example when
`global.cloudIntegrationEnabled: false` and only `dbaasAdapter.dbaasAggregatorRegistrationAddress` is configured.

**3. The DBaaS Operator namespace is wrong or the `RoleBinding` does not grant access**

Compare the namespace on the custom resource and in the `RoleBinding` with the actual DBaaS Operator namespace, and
check the permission:

```sh
kubectl -n <namespace> get physicaldatabase <release>-physical-db -o jsonpath='{.spec.operatorNamespace}'
kubectl -n <namespace> get rolebinding dbaas-operator-credentials-reader -o yaml
kubectl get serviceaccount -A | grep dbaas-operator
kubectl auth can-i get secrets/dbaas-<name>-adapter-secret \
  --as=system:serviceaccount:<operator-namespace>:dbaas-operator -n <namespace>
```

Both namespaces must match the namespace of the `dbaas-operator` ServiceAccount, and `can-i` must return `yes`. The
`Role` must allow `get` on the adapter secret (`dbaas-<name>-adapter-secret`, for example
`dbaas-opensearch-adapter-secret`).

If the namespaces do not match, set `dbaasAdapter.declarativeRegistration.operatorNamespace` and re-run `helm upgrade`.
A wrong namespace binds the `Role` to a ServiceAccount that does not exist, so DBaaS Operator cannot read the adapter
secret and the custom resource does not become ready.

If the `Role` and `RoleBinding` are missing, declarative registration was not active during Helm rendering. They are
created only when it is active. Re-run `helm upgrade`. If they are still missing, check the DBaaS adapter enablement, the
`PhysicalDatabase` CRD and `API_DBAAS_ADDRESS` as described above.

**4. The `PhysicalDatabase` custom resource is stuck or its health is `Degraded`**

Inspect the custom resource:

```sh
kubectl -n <namespace> describe physicaldatabase <release>-physical-db
kubectl -n <namespace> get physicaldatabase <release>-physical-db -o yaml
```

A resource in `phase: BackingOff` with `reason: AdapterError` means that DBaaS Operator cannot read the descriptor from
the adapter, typically because of `connect: connection refused` or a missing secret while OpenSearch and the adapter are
still starting. Wait until the OpenSearch cluster is green and the adapter pod is ready; the adapter restarts while
OpenSearch is not ready, and the controller retries automatically.

A resource with `reason: AggregatorError` and a `JDBC exception executing SQL ... current transaction is aborted`
message usually means that DBaaS Aggregator contains inconsistent state, for example a `PhysicalDatabase` resource left
over from a previous installation. Delete the resource with
`kubectl -n <namespace> delete physicaldatabase <release>-physical-db`, make sure that the DBaaS release includes the fix
for this problem (verified with DBaaS 6.17.0), and re-run `helm upgrade`.

If the resource has no status at all, or `status.observedGeneration` does not match `metadata.generation`, DBaaS Operator
does not process it. Check the DBaaS Operator logs and the operator namespace as described in step 3.

`Degraded` in the deployer or ArgoCD output is the health of the `PhysicalDatabase` custom resource, not the `/health`
response of the DBaaS adapter. Resolve the condition reported on the resource (`AdapterError`, `AggregatorError`, or the
RBAC error from step 3). If the resource is `Ready` but the deployer still reports `Degraded`, the ArgoCD resource
customization treats `phase: BackingOff` as `Degraded`. Re-sync the application, or update the customization so that
`BackingOff` is reported as `Progressing`.

### Recommendations

* Install the DBaaS CRD and DBaaS Operator before OpenSearch, and re-run `helm upgrade` if the CRD is installed later.
* Do not use the `/api/v1/dbaas/adapter/physical_database/force_registration` endpoint in declarative mode. It is not
  registered and returns `404`.

## Deployment Fails Because PVC Was Changed by the PVC Resizer Job

### Description

An external PVC resizer job replaced an OpenSearch PVC with a new size and recorded the previous size in the
`pvc-changed-by-job-from` annotation. The Helm render is rejected before anything is changed in the cluster if the
deployment parameter that holds the size still contains the old value, or if `resourceMigration.enabled` is `false`, so
nothing would remove the annotation. The OpenSearch StatefulSets and Deployments remain scaled to 0 until the deployment
succeeds.

### Alerts

Not applicable

### Stack trace

```text
Error: PVC pvc-opensearch-master-0 size after resize job is 10Gi but opensearch.master.persistence.size is 5Gi
```

```text
Error: resourceMigration.enabled must be true to remove annotation pvc-changed-by-job-from from PVCs
```

One error lists all problems, separated by semicolons.

### How to solve

1. Set every size parameter named in the error message (for example, `opensearch.master.persistence.size`) to the size
   its PVC actually requests. The requested size is shown in the message and can be checked with
   `kubectl get pvc <pvc-name> -n <namespace> -o jsonpath='{.spec.resources.requests.storage}'`.
2. Set `resourceMigration.enabled` to `true`, so that the pre-deploy resource migration job removes the
   `pvc-changed-by-job-from` annotation from the PVCs. If the job has to stay disabled, make sure that the size
   parameters match the PVCs and remove the annotation before the deployment. The chart then does not check these PVCs.
   PVCs that have the annotation show a value in the `CHANGED_FROM` column of the first command:

   ```bash
   kubectl get pvc -n <namespace> -o custom-columns='NAME:.metadata.name,CHANGED_FROM:.metadata.annotations.pvc-changed-by-job-from'
   kubectl annotate pvc <pvc-name> -n <namespace> pvc-changed-by-job-from-
   ```

3. Run the deployment again.

### Recommendations

For more details, refer to the
[Persistent Volume Extension and Reduction](https://github.com/Netcracker/qubership-opensearch/blob/main/docs/public/installation.md#persistent-volume-extension-and-reduction)
section of the Installation Guide.
