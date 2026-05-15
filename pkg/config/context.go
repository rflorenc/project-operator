package config

import (
	"context"
	"errors"
	"strings"
	"sync"
	"text/template"
	"time"

	"k8s.io/apimachinery/pkg/util/yaml"
)

const (
	// ConfigName name of the config file
	ConfigName                 = "config.yaml"
	defaultMailCredentialsPath = "/opt/go/mail-credentials"
	/* #nosec G101 (CWE-798) false positive - path to injected mail server secrets */
	envMailServerSecretPath = "MAIL_SERVER_SECRET_PATH"
	mailUsername            = "username"
	mailPassword            = "password"
)

var (
	currentConfig *Config
	initialized   = false
	once          sync.Once
)

// IsSet return true if the config is set
func IsSet() bool {
	return currentConfig != nil
}

// Reset reset the config - should only be used for test purposes
func Reset() {
	currentConfig = nil
}

// Update update the current config
func Update(m map[string]string) (bool, error) {
	changed := false
	if cfg, ok := m[ConfigName]; ok {
		nc := &Config{InternalConfig: InternalConfig{}}
		decoder := yaml.NewYAMLOrJSONDecoder(strings.NewReader(cfg), 20)
		if err := decoder.Decode(nc); err != nil {
			return false, err
		}

		// read mail templates
		nc.MailConfig.templates = readTemplates(m, ".gohtml")

		nc.resourceTemplates = readTemplates(m, ".tpl")

		if err := nc.MailConfig.readCredentials(); err != nil {
			return false, err
		}

		if err := nc.Validate(); err != nil {
			return false, err
		}

		changed = !nc.Equals(currentConfig)
		if changed {
			var err error
			nc.defaultNodeSelectorTemplate, err = template.New("default-node-selector").Parse(nc.NodeSelector.DefaultTemplate)
			if err != nil {
				return false, err
			}
			nc.requiredNodeSelectorTemplate, err = template.New("required-node-selector").Parse(nc.NodeSelector.RequiredTemplate)
			if err != nil {
				return false, err
			}

			currentConfig = nc
			initialized = true
		}
	}

	return changed, nil
}

type configCtxKeyType string

const configCtxKey configCtxKeyType = "config"

// GetConfig get the current config
func GetConfig() *Config {
	// wait for config loaded
	once.Do(func() {
		awaitInit := make(chan bool)
		defer close(awaitInit)

		go func() {
			for {
				if initialized {
					awaitInit <- true
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
		}()

		select {
		case <-time.After(30 * time.Second):
			panic(errors.New("config was not initialized"))
		case <-awaitInit:
			return
		}
	})

	return currentConfig.Clone()
}

// WithConfig get a context with config
func WithConfig(ctx context.Context) context.Context {
	return context.WithValue(ctx, configCtxKey, GetConfig())
}

// From get the config from the context
func From(ctx context.Context) *Config {
	user, ok := ctx.Value(configCtxKey).(*Config)
	if !ok {
		panic(errors.New("config was not added to context"))
	}
	return user
}
