# S3 storage

The `s3` file storage for [Kosatka](https://github.com/kosatka-cms/kosatka):
the site's public and private files in an S3-compatible bucket - AWS S3,
Yandex Object Storage, Google Cloud Storage (interoperability), Cloudflare
R2, DigitalOcean Spaces, MinIO, SeaweedFS - instead of the server's disk.

## Install

A site with packages from outside the engine builds its own binary
(`kosatka.Main`); `app module add` adds this one to it:

```bash
app module add github.com/kosatka-cms/kosatka-storage-s3
go build -o app .
```

Then set the storage in the site's config, with the keys in its
environment (never in the config file):

```yaml
files:
  storage: s3
  s3:
    endpoint: https://storage.yandexcloud.net
    region: ru-central1
    bucket: my-site
    prefix: blog/            # optional: the bucket's folder for this site
    public_url: https://my-site.storage.yandexcloud.net/blog/   # optional
```

```bash
FILES_S3_ACCESS_KEY=...
FILES_S3_SECRET_KEY=...
```

Copy the existing files into the bucket with `app files migrate` and
restart the site. The whole guide - how the files are served, the
private files' bucket, moving a site with files - is
[Files in object storage](https://kosatka-cms.github.io/kosatka/guides/file-storage/).

## Settings

| Key | Variable | |
|---|---|---|
| `files.s3.endpoint` | `FILES_S3_ENDPOINT` | the storage's address, `https://...` (`http://` - without TLS) |
| `files.s3.region` | `FILES_S3_REGION` | the bucket's region |
| `files.s3.bucket` | `FILES_S3_BUCKET` | the bucket |
| `files.s3.prefix` | `FILES_S3_PREFIX` | the bucket's folder for the site's files |
| `files.s3.public_url` | `FILES_S3_PUBLIC_URL` | where the bucket or its CDN serves the files itself; empty - the site serves them |
| `files.s3.path_style` | `FILES_S3_PATH_STYLE` | `true` - `<endpoint>/<bucket>` addresses (MinIO, SeaweedFS, some providers) |
| - | `FILES_S3_ACCESS_KEY`, `FILES_S3_SECRET_KEY` | the key |
| `files.private_s3.bucket` | `FILES_PRIVATE_S3_BUCKET` | the private files' bucket (`files.private_storage: s3`), reached with `files.s3`'s endpoint and keys |
| `files.private_s3.prefix` | `FILES_PRIVATE_S3_PREFIX` | its folder for the site's files |

The site refuses to start when the private files would be where the
public files' address reaches: the public bucket with the same prefix,
one inside the other, or no prefix.

## Development

```bash
go test ./...                      # the unit tests
./scripts/test_integration.sh      # and the tests on SeaweedFS (Docker)
```

## Releases

Each `vX.Y.Z` tag on main publishes a
[GitHub release](../../releases) with notes from the merged pull
requests (`.github/workflows/release.yml`). A site with the storage sees
a newer release on its status report; a release fixing a security issue
has a `## Security` section in its notes, and sites mark it as a
security update.

## License

[MIT](LICENSE)
