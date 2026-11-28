package lang_test

import (
	"testing"

	"github.com/canonflow/backend-starter/lang"
	"github.com/stretchr/testify/assert"
)

func TestLang_ValidFallback(t *testing.T) {
	_, err := lang.New("en")

	assert.Nil(t, err)
}

func TestLang_InvalidFallback(t *testing.T) {
	_, err := lang.New("ar_SA")

	assert.NotNil(t, err)
}

func TestLang_ValidLocale(t *testing.T) {
	bundle, _ := lang.New("en")

	trans := bundle.Locale("id")
	validationMessageRequired := trans.Get("validation.required", lang.Replace{
		"attribute": "email",
	})

	validationMessageMin := trans.Get("validation.min.string", lang.Replace{
		"attribute": "password",
		"min":       "8",
	})

	validationNotFound := trans.Get("mock.message")
	assert.Equal(t, "Kolom email wajib diisi.", validationMessageRequired)
	assert.Equal(t, "password minimal 8 karakter.", validationMessageMin)
	assert.Equal(t, "mock.message", validationNotFound)
}

func TestLang_Fallback(t *testing.T) {
	bundle, _ := lang.New("en")

	trans := bundle.Locale("ar_SA")
	validationMessageRequired := trans.Get("validation.required", lang.Replace{
		"attribute": "email",
	})

	validationMessageMin := trans.Get("validation.min.string", lang.Replace{
		"attribute": "password",
		"min":       "8",
	})

	validationNotFound := trans.Get("mock.message")
	assert.Equal(t, "The email field is required.", validationMessageRequired)
	assert.Equal(t, "The password must be at least 8 characters.", validationMessageMin)
	assert.Equal(t, "mock.message", validationNotFound)
}
