# Crossplane release provenance example

This synthetic Helm chart defines a namespaced Crossplane API that renders a
ConfigMap. The [release workflow](.github/workflows/release.yml) calls the
public Crossplane workflow with GitHub build provenance enabled. A separate
job runs a [Go test](tests/provenance_test.go) that verifies the chart, generated
docs and OCI digest against GitHub's attestation store. It also checks that
changing the chart bytes invalidates verification against the original bundle.
The [CI workflow](.github/workflows/ci.yml) checks the source on branch pushes
and can call the shared GitVersion workflow after checks pass. The release
workflow also accepts a manually pushed stable tag.

[Release runs](https://github.com/vhco-pro/crossplane-release-example/actions/workflows/release.yml) ·
[Release files](https://github.com/vhco-pro/crossplane-release-example/releases)
