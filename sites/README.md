# Sites

The sites in this first table deploy from this repository. Edit them here.

| Site | Live at | Copied from | Vercel Root Directory |
| --- | --- | --- | --- |
| `concordia/` | [concordia-bice.vercel.app](https://concordia-bice.vercel.app) | [`WillBeebe/concordia`](https://github.com/WillBeebe/concordia) at `cf87cc1` | `sites/concordia/site` |
| `fabrica/` | [fabrica.fyi](https://fabrica.fyi) | [`WillBeebe/fabrica`](https://github.com/WillBeebe/fabrica) at `e7a6d9a` | `sites/fabrica/site` |
| `speculum/` | [speculum.fyi](https://speculum.fyi) | [`WillBeebe/speculum`](https://github.com/WillBeebe/speculum) at `221f6f2` | `sites/speculum/site` |
| `vestigium/` | [vestigium.fyi](https://vestigium.fyi) | [`WillBeebe/vestigium`](https://github.com/WillBeebe/vestigium) at `a318fc1` | `sites/vestigium/site` |

## Prepared for cutover

These modules are preview candidates. The original deployments remain authoritative until each project switches. The URLs below are canonical targets, not confirmation of live routing.

| Site | Target | Source snapshot | Proposed Vercel Root Directory |
| --- | --- | --- | --- |
| [Cogitamus](cogitamus/) | [cogitamus.fyi](https://cogitamus.fyi/) | [6825c84](https://github.com/WillBeebe/cogitamus/tree/6825c84/site) | `sites/cogitamus/site` |
| [Nectere Extensions](nectere-extensions/) | [catena.fyi/extensions/](https://catena.fyi/extensions/) | [afdc6ab](https://github.com/WillBeebe/nectere-extensions/tree/afdc6ab/site) | `sites/nectere-extensions/site` |
| [Nexum](nexum/) | [nexum.fyi](https://nexum.fyi/) | [0b5b4d0](https://github.com/WillBeebe/nexum/tree/0b5b4d0/site) | `sites/nexum/site` |
| [Posta](posta/) | [catena.fyi/posta/](https://catena.fyi/posta/) | [7357bcc](https://github.com/WillBeebe/posta/tree/7357bcc/site) | `sites/posta/site` |

1. Compare the source snapshot with the latest leaf revision. Reconcile edits before previewing. Allow build inputs above the project root for the parent Go module and configure Go 1.27 or a Go toolchain with automatic version selection.
2. Check rendered pages, redirects, headers, setup briefs and assets against the old deployment. Verify both externally hosted Blue Jeans MP4 downloads (not included in Git), keep the Extensions project alias used by Catena's rewrite, and confirm a Posta route on the hub before announcing it.
3. Switch the existing project only after preview approval. Smoke-test the public URL; roll back to the previous deployment if necessary. Then move the row above and retire the leaf site and redundant CI in a separate change.

## Local checks

Each site is its own Go module. From `sites/<name>`:

```sh
GOWORK=off go run ./cmd/<name>-site --check
GOWORK=off go test ./...
```

Where a site has `site_policy_test.go`, its browser behaviour test needs `gjs` and is skipped without it.
