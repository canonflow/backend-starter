package security

import "github.com/canonflow/backend-starter/internal/app/security/repository"

const (
	AES_CBC = iota + 1
	AES_GCM
)

func ResolveSecurity(algo int) repository.ISecurity {
	switch algo {
	case AES_CBC:
		return repository.NewAESCBCSecurity()
	case AES_GCM:
		return repository.NewAesGCMSecurity()
	default:
		return repository.NewAESCBCSecurity()
	}
}
