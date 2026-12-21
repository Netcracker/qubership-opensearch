# Copyright 2024-2025 NetCracker Technology Corporation
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

import argparse
import os
import shutil
import tempfile
import unittest
from unittest.mock import patch

import evict
from evict import Evict, SNAPSHOT_REPOSITORY_NAME

SNAPSHOT_NAME = '20261104t010000'


class EvictTests(unittest.TestCase):

  def setUp(self):
    self._dir = tempfile.TemporaryDirectory()
    self.folder = os.path.join(self._dir.name, SNAPSHOT_NAME)
    os.makedirs(self.folder)
    parser = argparse.ArgumentParser()
    parser.add_argument('folder')
    evict.args = parser.parse_args([self.folder])

  def tearDown(self):
    self._dir.cleanup()

  @patch('curator.DeleteSnapshots')
  @patch('curator.SnapshotList')
  @patch('utils.prepare_elasticsearch_client')
  def test_snapshot_is_filtered_by_folder_name(self, mock_prepare_client, mock_snapshot_list,
                                               mock_delete_snapshots):
    mock_client = mock_prepare_client.return_value
    snapshot_list = mock_snapshot_list.return_value
    snapshot_list.snapshots = [SNAPSHOT_NAME]

    Evict().evict()

    mock_snapshot_list.assert_called_once_with(client=mock_client, repository=SNAPSHOT_REPOSITORY_NAME)
    snapshot_list.filter_by_regex.assert_called_once_with(kind='regex', value=SNAPSHOT_NAME, exclude=False)

  @patch('curator.DeleteSnapshots')
  @patch('curator.SnapshotList')
  @patch('utils.prepare_elasticsearch_client')
  def test_snapshot_is_deleted_before_folder_removal(self, mock_prepare_client, mock_snapshot_list,
                                                     mock_delete_snapshots):
    snapshot_list = mock_snapshot_list.return_value
    snapshot_list.snapshots = [SNAPSHOT_NAME]
    delete_action = mock_delete_snapshots.return_value
    delete_action.do_action.side_effect = lambda: self.assertTrue(os.path.isdir(self.folder))

    Evict().evict()

    mock_delete_snapshots.assert_called_once_with(slo=snapshot_list, retry_interval=100)
    delete_action.do_action.assert_called_once()
    self.assertFalse(os.path.exists(self.folder))

  @patch('curator.DeleteSnapshots')
  @patch('curator.SnapshotList')
  @patch('utils.prepare_elasticsearch_client')
  def test_folder_is_kept_when_snapshot_delete_fails(self, mock_prepare_client, mock_snapshot_list,
                                                     mock_delete_snapshots):
    mock_snapshot_list.return_value.snapshots = [SNAPSHOT_NAME]
    mock_delete_snapshots.return_value.do_action.side_effect = RuntimeError('in progress')

    with self.assertRaises(RuntimeError) as context:
      Evict().evict()

    self.assertEqual(str(context.exception), 'in progress')
    self.assertTrue(os.path.isdir(self.folder))

  @patch('curator.DeleteSnapshots')
  @patch('curator.SnapshotList')
  @patch('utils.prepare_elasticsearch_client')
  def test_missing_snapshot_skips_delete_and_removes_folder(self, mock_prepare_client, mock_snapshot_list,
                                                            mock_delete_snapshots):
    mock_snapshot_list.return_value.snapshots = []

    Evict().evict()

    mock_delete_snapshots.assert_not_called()
    self.assertFalse(os.path.exists(self.folder))

  @patch('curator.DeleteSnapshots')
  @patch('curator.SnapshotList')
  @patch('utils.prepare_elasticsearch_client')
  def test_already_removed_folder_is_ignored(self, mock_prepare_client, mock_snapshot_list,
                                             mock_delete_snapshots):
    mock_snapshot_list.return_value.snapshots = [SNAPSHOT_NAME]
    shutil.rmtree(self.folder)

    Evict().evict()

    mock_delete_snapshots.return_value.do_action.assert_called_once()


if __name__ == '__main__':
  unittest.main()
