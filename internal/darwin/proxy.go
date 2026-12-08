//go:build darwin && !ios

package darwin

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo/internal/platform"
)

// Session proxies (mygo.Session.SetProxy): WKWebsiteDataStore takes
// Network framework proxy configurations from macOS 14 on.

var proxyAPI struct {
	once                   sync.Once
	err                    error
	endpointCreateHost     func(host, port string) uintptr
	configCreateHTTP       func(endpoint, tlsOptions uintptr) uintptr
	configSetCredentials   func(config uintptr, username, password string)
	configSetFailoverAllow func(config uintptr, allowed bool)
}

func loadProxyAPI() error {
	proxyAPI.once.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/Network.framework/Network", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			proxyAPI.err = fmt.Errorf("%w: %w", errors.ErrUnsupported, err)
			return
		}
		for _, f := range []struct {
			fn   any
			name string
		}{
			{&proxyAPI.endpointCreateHost, "nw_endpoint_create_host"},
			{&proxyAPI.configCreateHTTP, "nw_proxy_config_create_http_connect"},
			{&proxyAPI.configSetCredentials, "nw_proxy_config_set_username_and_password"},
			{&proxyAPI.configSetFailoverAllow, "nw_proxy_config_set_failover_allowed"},
		} {
			// The proxy_config functions came with macOS 14.
			if _, err := purego.Dlsym(lib, f.name); err != nil {
				proxyAPI.err = fmt.Errorf("%w: session proxies need macOS 14", errors.ErrUnsupported)
				return
			}
			purego.RegisterLibFunc(f.fn, lib, f.name)
		}
	})
	return proxyAPI.err
}

// SetProxy sends the store's connections through p, or the system's way
// again for nil.
func (s *dataStore) SetProxy(p *platform.Proxy) error {
	if s.closed {
		return errors.New("mygo: session proxy: the store is closed")
	}
	if err := loadProxyAPI(); err != nil {
		return err
	}
	var err error
	withPool(func() {
		if !sendBool(s.store, "respondsToSelector:", uintptr(sel("setProxyConfigurations:"))) {
			err = fmt.Errorf("%w: session proxies need macOS 14", errors.ErrUnsupported)
			return
		}
		if p == nil {
			send(s.store, "setProxyConfigurations:", uintptr(nsArray()))
			return
		}
		endpoint := id(proxyAPI.endpointCreateHost(p.Host, p.Port))
		if endpoint == 0 {
			err = fmt.Errorf("mygo: session proxy: invalid address %s:%s", p.Host, p.Port)
			return
		}
		defer release(endpoint)
		config := id(proxyAPI.configCreateHTTP(uintptr(endpoint), 0))
		if config == 0 {
			err = errors.New("mygo: session proxy: the system made no configuration")
			return
		}
		defer release(config)
		if p.Username != "" || p.Password != "" {
			proxyAPI.configSetCredentials(uintptr(config), p.Username, p.Password)
		}
		proxyAPI.configSetFailoverAllow(uintptr(config), false)
		send(s.store, "setProxyConfigurations:", uintptr(nsArray(config)))
	})
	return err
}
