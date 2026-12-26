package natsbackend

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBackend_Config(t *testing.T) {
	t.Run("default", func(_t *testing.T) {
		t := testBackend(_t)

		resp, err := ReadConfig(t, backendConfigEntry{})
		RequireNoRespError(t, resp, err)

		assert.Equal(t, false, resp.Data["implicit_revocations_enabled"])
	})

	t.Run("write true", func(_t *testing.T) {
		t := testBackend(_t)

		resp, err := WriteConfig(t, backendConfigEntry{}, map[string]any{
			"implicit_revocations_enabled": true,
		})
		RequireNoRespError(t, resp, err)

		resp, err = ReadConfig(t, backendConfigEntry{})
		RequireNoRespError(t, resp, err)

		assert.Equal(t, true, resp.Data["implicit_revocations_enabled"])
	})

	t.Run("write false", func(_t *testing.T) {
		t := testBackend(_t)

		resp, err := WriteConfig(t, backendConfigEntry{}, map[string]any{
			"implicit_revocations_enabled": true,
		})
		RequireNoRespError(t, resp, err)

		resp, err = UpdateConfig(t, backendConfigEntry{}, map[string]any{
			"implicit_revocations_enabled": false,
		})
		RequireNoRespError(t, resp, err)

		resp, err = ReadConfig(t, backendConfigEntry{})
		RequireNoRespError(t, resp, err)

		assert.Equal(t, false, resp.Data["implicit_revocations_enabled"])
	})

	t.Run("delete resets to default", func(_t *testing.T) {
		t := testBackend(_t)

		resp, err := WriteConfig(t, backendConfigEntry{}, map[string]any{
			"implicit_revocations_enabled": true,
		})
		RequireNoRespError(t, resp, err)

		resp, err = DeleteConfig(t, backendConfigEntry{}, nil)
		RequireNoRespError(t, resp, err)

		resp, err = ReadConfig(t, backendConfigEntry{})
		RequireNoRespError(t, resp, err)

		assert.Equal(t, false, resp.Data["implicit_revocations_enabled"])
	})
}
