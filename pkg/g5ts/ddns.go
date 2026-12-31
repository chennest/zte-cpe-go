package g5ts

import (
	"context"
	"fmt"
)

type flqdRawDDNS struct {
	Enable    *bool          `json:"enable"`
	Account   *string        `json:"accout"`
	Password  *string        `json:"password"`
	Mode      *string        `json:"mode"`
	Service   *string        `json:"service"`
	Domain    *string        `json:"domain"`
	Hash      *string        `json:"hash"`
	Status    *string        `json:"status"`
	Providers []string       `json:"providers"`
	Extra     map[string]any `json:"-"`
}

func (v *flqdRawDDNS) UnmarshalJSON(data []byte) error {
	type plain flqdRawDDNS
	var decoded plain
	fields := flqdStringFieldKinds("accout", "password", "mode", "service", "domain", "hash", "status")
	fields["enable"] = flqdBoolField
	fields["providers"] = flqdLenientStringsField
	extra, err := flqdUnmarshalObject(data, &decoded, fields)
	if err != nil {
		return err
	}
	*v = flqdRawDDNS(decoded)
	v.Extra = extra
	if v.Providers == nil {
		v.Providers = []string{}
	}
	return nil
}

// DDNSInfo contains decrypted account and password values.
type DDNSInfo struct {
	Enabled   bool           `json:"enabled"`
	Mode      *string        `json:"mode"`
	Service   *string        `json:"service"`
	Account   string         `json:"account"`
	Password  string         `json:"password"`
	Domain    *string        `json:"domain"`
	Hash      *string        `json:"hash"`
	Status    *string        `json:"status"`
	Providers []string       `json:"providers"`
	Extra     map[string]any `json:"-"`
}

func (v DDNSInfo) MarshalJSON() ([]byte, error) {
	type plain DDNSInfo
	if v.Providers == nil {
		v.Providers = []string{}
	}
	return flqdMarshalObject(plain(v), v.Extra)
}

type DDNSSettings struct {
	Enabled  bool   `json:"enabled"`
	Mode     string `json:"mode"`
	Service  string `json:"service"`
	Account  string `json:"account"`
	Password string `json:"password"`
	Domain   string `json:"domain"`
	Hash     string `json:"hash"`
}

type RouterGetDDNSCommand struct{}

func (c *RouterGetDDNSCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterGetDDNSCommand) Method() string      { return "router_get_ddns" }
func (c *RouterGetDDNSCommand) Authenticated() bool { return true }

// RouterSetDDNSCommand intentionally keeps the firmware's misspelled accout key.
type RouterSetDDNSCommand struct {
	Enable   int     `json:"enable"`
	Account  *string `json:"accout,omitempty"`
	Password *string `json:"password,omitempty"`
	Mode     *string `json:"mode,omitempty"`
	Service  *string `json:"service,omitempty"`
	Domain   *string `json:"domain,omitempty"`
	Hash     *string `json:"hash,omitempty"`
}

func (c *RouterSetDDNSCommand) Module() string      { return "zwrt_router.api" }
func (c *RouterSetDDNSCommand) Method() string      { return "router_set_ddns" }
func (c *RouterSetDDNSCommand) Authenticated() bool { return true }

func (c *G5tsClient) DDNSInfo(ctx context.Context) (DDNSInfo, error) {
	var raw flqdRawDDNS
	command := &RouterGetDDNSCommand{}
	if err := c.call(ctx, command.Module(), command.Method(), command, &raw); err != nil {
		return DDNSInfo{}, fmt.Errorf("failed to get DDNS settings: %w", err)
	}
	decrypt := func(value *string) (string, error) {
		if value == nil || *value == "" {
			return "", nil
		}
		return flqdDecryptBase64(c, *value)
	}
	account, err := decrypt(raw.Account)
	if err != nil {
		return DDNSInfo{}, fmt.Errorf("failed to decrypt DDNS account: %w", err)
	}
	password, err := decrypt(raw.Password)
	if err != nil {
		return DDNSInfo{}, fmt.Errorf("failed to decrypt DDNS password: %w", err)
	}
	return DDNSInfo{
		Enabled: raw.Enable != nil && *raw.Enable, Mode: raw.Mode, Service: raw.Service,
		Account: account, Password: password, Domain: raw.Domain, Hash: raw.Hash,
		Status: raw.Status, Providers: raw.Providers, Extra: raw.Extra,
	}, nil
}

// DDNSSet disables DDNS with enable:0 alone. When enabling, account and password
// are base64 encoded before AES-GCM encryption, and hash is sent only for freedns.
func (c *G5tsClient) DDNSSet(ctx context.Context, settings *DDNSSettings) error {
	command := &RouterSetDDNSCommand{}
	if settings.Enabled {
		account, err := flqdEncryptBase64(c, settings.Account)
		if err != nil {
			return err
		}
		password, err := flqdEncryptBase64(c, settings.Password)
		if err != nil {
			return err
		}
		command.Enable = 1
		command.Account = &account
		command.Password = &password
		command.Mode = &settings.Mode
		command.Service = &settings.Service
		command.Domain = &settings.Domain
		if settings.Service == "freedns.afraid.org" {
			command.Hash = &settings.Hash
		}
	}
	if _, err := c.sendCommand(ctx, command); err != nil {
		return fmt.Errorf("failed to set DDNS: %w", err)
	}
	return nil
}
