# Crossplane release provenance example

This synthetic Helm chart defines a namespaced Crossplane API that renders a
ConfigMap. The [rehearsal workflow](.github/workflows/provenance.yml) calls the
public Crossplane workflow with GitHub build provenance enabled. A separate
job downloads the release and checks the chart, generated docs and OCI digest
against GitHub's attestation store. It also checks that changing the chart bytes
invalidates verification.

[Rehearsal runs](https://github.com/vhco-pro/crossplane-release-example/actions/workflows/provenance.yml) ·
[Release files](https://github.com/vhco-pro/crossplane-release-example/releases)
