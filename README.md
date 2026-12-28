# Helm release example

This example publishes a small ConfigMap chart through the shared Helm release
workflow. The [CI caller](.github/workflows/ci.yml) checks branch pushes and can
call the shared GitVersion workflow. The [release caller](.github/workflows/release.yml)
accepts a stable Git tag and runs a [Go test](tests/provenance_test.go) against
the public GitHub Release and the OCI package.

[Release runs](https://github.com/vhco-pro/helm-release-example/actions/workflows/release.yml) ·
[Release files](https://github.com/vhco-pro/helm-release-example/releases)
