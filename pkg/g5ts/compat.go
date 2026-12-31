package g5ts

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// goCommand describes a ubus request without requiring a Go type per RPC.
// Feature implementations still keep their public request/response structs.
type goCommand struct {
	module, method string
	args           any
}

func (c goCommand) Module() string      { return c.module }
func (c goCommand) Method() string      { return c.method }
func (c goCommand) Authenticated() bool { return true }
func (c goCommand) MarshalJSON() ([]byte, error) {
	if c.args == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(c.args)
}
func cmd(module, method string, args any) UbusCommand { return goCommand{module, method, args} }

// UbusContextError identifies the RPC that failed.
type UbusContextError struct {
	Object, Method string
	Err            error
}

func (e *UbusContextError) Error() string {
	return fmt.Sprintf("ubus %s.%s: %v", e.Object, e.Method, e.Err)
}
func (e *UbusContextError) Unwrap() error { return e.Err }

// IsNotFound allows optional collectors to skip APIs missing on custom firmware.
func IsNotFound(err error) bool {
	var rpcErr *ubusError
	if errors.As(err, &rpcErr) {
		return rpcErr.Code == -32000 || rpcErr.Code == -32601
	}
	var statusErr *ubusStatusError
	return errors.As(err, &statusErr) && (statusErr.Code == 3 || statusErr.Code == 4)
}

func IsAccessDenied(err error) bool {
	var rpcErr *ubusError
	return errors.As(err, &rpcErr) && rpcErr.Code == -32002
}

func (c *G5tsClient) call(ctx context.Context, module, method string, args, out any) error {
	data, err := c.sendCommand(ctx, cmd(module, method, args))
	if err != nil {
		return fmt.Errorf("%s.%s: %w", module, method, err)
	}
	if out == nil {
		return nil
	}
	if p, ok := out.(*json.RawMessage); ok {
		*p = data
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("parse %s.%s response: %w", module, method, err)
	}
	return nil
}

func (c *G5tsClient) raw(ctx context.Context, module, method string, args any) (json.RawMessage, error) {
	var out json.RawMessage
	err := c.call(ctx, module, method, args, &out)
	return out, err
}

func setupEncryption(ctx context.Context, c *G5tsClient) error {
	if c.aesKeySet {
		return nil
	}
	var cert struct {
		Result string `json:"result"`
	}
	if err := c.call(ctx, "zwrt_web", "web_crt_get", map[string]any{}, &cert); err != nil {
		return err
	}
	block, _ := pem.Decode([]byte(cert.Result))
	if block == nil {
		raw, err := base64.StdEncoding.DecodeString(strings.Map(func(r rune) rune {
			if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(cert.Result), "-----BEGIN PUBLIC KEY-----"), "-----END PUBLIC KEY-----")))
		if err != nil {
			return fmt.Errorf("decode router public key: %w", err)
		}
		block = &pem.Block{Type: "PUBLIC KEY", Bytes: raw}
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("parse router public key: %w", err)
	}
	rsaKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("router certificate is not RSA")
	}
	key := [32]byte{}
	if _, err = rand.Read(key[:]); err != nil {
		return err
	}
	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, rsaKey, []byte(fmt.Sprintf("%x", key)))
	if err != nil {
		return err
	}
	if err := c.call(ctx, "zwrt_web", "web_http_enstr_set", map[string]string{
		"web_enstr": base64.StdEncoding.EncodeToString(ciphertext),
	}, nil); err != nil {
		return err
	}
	c.aesKey = key
	c.aesKeySet = true
	return nil
}

func (c *G5tsClient) encrypt(plaintext string) (string, error) {
	if !c.aesKeySet {
		return "", fmt.Errorf("router encryption is not established")
	}
	return encryptBase64(c.aesKey, plaintext)
}

func (c *G5tsClient) decrypt(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if !c.aesKeySet {
		return "", fmt.Errorf("router encryption is not established")
	}
	return decryptBase64(c.aesKey, value)
}

func (c *G5tsClient) decryptLossy(value string) string {
	out, err := c.decrypt(value)
	if err != nil {
		return value
	}
	return out
}

// Encrypt masks a sensitive argument using the router's negotiated AES key.
// It requires a successful Login and the AES key exchange.
func (c *G5tsClient) Encrypt(plaintext string) (string, error) {
	return c.encrypt(plaintext)
}

// Decrypt retrieves a sensitive value using the router's negotiated AES key.
func (c *G5tsClient) Decrypt(ciphertext string) (string, error) {
	return c.decrypt(ciphertext)
}

func stringValue(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		if x {
			return "1"
		}
		return "0"
	default:
		return ""
	}
}

func intValue(v any) (int64, bool) {
	switch x := v.(type) {
	case float64:
		return int64(x), true
	case json.Number:
		n, e := x.Int64()
		return n, e == nil
	case string:
		n, e := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		return n, e == nil
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}

func boolValue(v any) (bool, bool) {
	if n, ok := intValue(v); ok {
		return n != 0, true
	}
	switch strings.ToLower(strings.TrimSpace(stringValue(v))) {
	case "true", "on", "yes", "enable", "enabled":
		return true, true
	case "false", "off", "no", "disable", "disabled":
		return false, true
	}
	return false, false
}

func decodeMap(data json.RawMessage) (map[string]any, error) {
	var out map[string]any
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.UseNumber()
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}
