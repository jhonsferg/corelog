// Package git is the GitHub and GitLab integration hexagon: connections that receive the webhooks of a repository
// host, and links between issues and the commits, branches and requests that mention their keys.
package git

import (
	httpadapter "github.com/jhonsferg/corelog/modules/git/adapter/in/http"
	"github.com/jhonsferg/corelog/modules/git/application/port"
	"github.com/jhonsferg/corelog/modules/git/application/usecase"
	"github.com/jhonsferg/corelog/platform/crypto"
)

// Module bundles the service and the HTTP handler.
type Module struct {
	Service *usecase.Service
	Handler *httpadapter.Handler
}

// NewModule wires the use cases. publicURL is the address the providers reach the API at.
func NewModule(deps usecase.Deps, jwtSecret, publicURL string) *Module {
	service := usecase.NewService(deps)
	return &Module{Service: service, Handler: httpadapter.NewHandler(service, jwtSecret, publicURL)}
}

// CipherBox adapts a crypto.Cipher to port.SecretBox. Its associated data differs from the webhook secrets, so a
// sealed value of one feature cannot be opened as the other.
type CipherBox struct{ Cipher *crypto.Cipher }

var _ port.SecretBox = CipherBox{}

var secretAAD = []byte("corelog git connection secret")

// Seal encrypts a secret with AES-GCM.
func (b CipherBox) Seal(plain string) ([]byte, error) { return b.Cipher.Seal([]byte(plain), secretAAD) }

// Open decrypts a sealed secret.
func (b CipherBox) Open(sealed []byte) (string, error) {
	plain, err := b.Cipher.Open(sealed, secretAAD)
	return string(plain), err
}
