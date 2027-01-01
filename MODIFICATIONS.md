# This is a modified copy of Hangar

We modified [Hangar v1.4.3](https://github.com/hangar-hub/hangar/releases/tag/v1.4.3) (commit `cd241a48bd6ba0db3f68552c8da8c905cbdd806c`) for a home lab. The Hangar authors do not publish or support this copy. The [Elastic License 2.0](LICENSE) and the [upstream notices](NOTICE) apply.

- Restored the missing end of the SecLists licence.
- Stopped conversion and indexing Jobs from repeatedly queuing each other when a Mirror holds only part of a dataset's Parquet export.
- Extended Repo search to match descriptions, tags and card titles.
- Added card titles and descriptions to the API summaries, lists, Collections and Repo pages. Lists omit the `datasets/` prefix from the visible name but keep the full ID for screen readers.
- Added `storage.s3.redirect_hosts` to redirect Hub API downloads of LFS objects to S3 on selected hosts while streaming them through Hangar on other hosts.
- Changed the CLI to use HTTP/1.1 and download up to eight files at once, each over its own connection.

Run `git log --reverse -p v1.4.3..HEAD` to review the changes.
