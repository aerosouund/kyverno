package imageverify

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"unsafe"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/v1/remote/transport"
)

type MultiAuthTransport struct {
	inner http.RoundTripper
	auths []authn.Authenticator
}

func NewMultiAuthTransport(target authn.Resource, kcs ...authn.Keychain) (http.RoundTripper, error) {
	auths := make([]authn.Authenticator, 0, len(kcs))
	for _, kc := range kcs {
		a, err := kc.Resolve(target) // call with what ? what gets passed during initializing the fetcher ?
		if err != nil {
			return nil, err
		}
		auths = append(auths, a)
	}

	w := &transport.Wrapper{}

	v := reflect.ValueOf(w).Elem().FieldByName("inner")
	if !v.IsValid() {
		return nil, errors.New("transport.Wrapper has no field 'inner'")
	}

	reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).
		Elem().
		Set(reflect.ValueOf(&MultiAuthTransport{auths: auths}))

	return w, nil
}

func (t *MultiAuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	for _, auth := range t.auths {
		newReq := req.Clone(req.Context())

		// we arent using the auth for now
		if _, err := auth.Authorization(); err != nil {
			return nil, err
		}

		resp, err := http.DefaultTransport.RoundTrip(newReq)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode != http.StatusUnauthorized {
			return resp, nil
		}

		resp.Body.Close()
	}

	return nil, fmt.Errorf("all authenticators failed")
}
