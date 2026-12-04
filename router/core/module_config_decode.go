package core

import "github.com/mitchellh/mapstructure"

// decodeModuleConfig decodes custom-module configuration, including duration
// values written using Go's standard duration syntax such as "60s".
func decodeModuleConfig(input any, output any) error {
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook: mapstructure.StringToTimeDurationHookFunc(),
		Result:     output,
	})
	if err != nil {
		return err
	}

	return decoder.Decode(input)
}
