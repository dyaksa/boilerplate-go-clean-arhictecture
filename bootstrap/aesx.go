package bootstrap

import (
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/aesx"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/hmacx"
)

func NewAESX(env *Env) aesx.Aesx {
	return aesx.NewAesx(aesx.AESCBC, []byte(env.CryptoAESKey))
}

func NewHMACX(env *Env) hmacx.Hmacx {
	return hmacx.NewHMAC([]byte(env.CryptoHMACKey))
}
