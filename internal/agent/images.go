package agent

import (
	"strings"

	"github.com/distribution/reference"
)

// The third-party images Dockflow runs on servers by default. Each is pinned to a release and to
// the digest of its multi-platform index, so that every server on a version of Dockflow runs the
// same images, on amd64 and arm64 alike. scripts/bump-images.sh moves each one to the newest
// release of its major version; the CI then runs the e2e suite on them.
const (
	// DefaultSwitchImage is the official Caddy image: the switch, and the server of files routes.
	DefaultSwitchImage = "caddy:2.11.9@sha256:ba5419d52b77fc3e52d78418342ed27f009d9d36dbae790d12a5dfbbde1b4ab7"
	// DefaultRegistryImage is the CNCF distribution registry: the server-local registry.
	DefaultRegistryImage = "registry:3.1.5@sha256:b16f50434f3fc0f545c4b340b166b0d80f229c027859729bff1407396d006586"
	// DefaultResticImage is restic's official image, which backups run.
	DefaultResticImage = "restic/restic:0.20.0@sha256:93999df80d4ac6cb148e82d2ef1fe6a81996f17ff535e772723538211b31555a"
)

// sameRepository tells whether two image references name the same repository, whatever their
// tags and digests: caddy and docker.io/library/caddy are one.
func sameRepository(a, b string) bool {
	if strings.HasPrefix(a, "sha256:") || strings.HasPrefix(b, "sha256:") {
		return false
	}
	na, err := reference.ParseNormalizedNamed(a)
	if err != nil {
		return false
	}
	nb, err := reference.ParseNormalizedNamed(b)
	return err == nil && na.Name() == nb.Name()
}
