# This is a modified copy of Hangar

Hangar is by the Hangar authors, <https://github.com/hangar-hub/hangar>, under the [Elastic License 2.0](LICENSE). This copy is kept for one home lab. It is not published or supported by the Hangar authors.

It is version 1.4.2 (commit `d5099bc73e53313a7860ccc7d62c6982abc7bd57`) with these changes, one commit each:

- `hangar import --from-hf-cache` hashes files from the shared blob store that newer versions of `huggingface_hub` use. It took their Xet hashes for SHA-256 hashes and skipped them.
- Searches also match descriptions, tags and card titles.
- Lists of models and datasets, collections, and their pages, show the title and description of the card. Lists leave the `datasets/` prefix out of the visible name, which cut names short.
- The SecLists licence is complete.
- A mirrored dataset whose Parquet export is only partly pulled is converted once. It was converted again without end, about once a second.
- `storage.s3.redirect_hosts` names hosts on which Hub API downloads go straight to the S3 endpoint while other hosts stream through Hangar.
- The `hangar` CLI downloads eight files at once, each on its own connection. It put four on one HTTP/2 connection, which halved the speed on a fast network.

To see them: `git log -p v1.4.2..HEAD`.
