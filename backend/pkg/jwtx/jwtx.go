package jwtx

import (
	"apartner/pkg/cachex"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JwtConf struct {
	Secrets map[string]struct {
		PrivateKey string `json:",optional"`
		PublicKey  string `json:",optional"`
	}
}

type KeyPair struct {
	PrivateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
}

type Jwtx struct {
	keyPairs map[string]*KeyPair
	cache    cachex.Cache
}

func NewJwtx(conf JwtConf, cache cachex.Cache) *Jwtx {

	keyPairs := make(map[string]*KeyPair, len(conf.Secrets))
	for issuer, secret := range conf.Secrets {
		privateKey, _ := base64.StdEncoding.DecodeString(secret.PrivateKey)
		publicKey, _ := base64.StdEncoding.DecodeString(secret.PublicKey)
		keyPairs[issuer] = &KeyPair{
			PrivateKey: privateKey,
			PublicKey:  publicKey,
		}
	}

	if cache == nil {
		cache = cachex.NewMemoryCache(nil)
	}

	return &Jwtx{
		keyPairs: keyPairs,
		cache:    cache,
	}
}

func (s *Jwtx) SignToken(issuer string, expire int64, customClaims map[string]interface{}) (string, error) {
	// get key pair
	keyPair, ok := s.keyPairs[issuer]
	if !ok || keyPair == nil || keyPair.PrivateKey == nil {
		return "", fmt.Errorf("issuer %s not found", issuer)
	}
	claims := jwt.MapClaims{}
	// jwt id
	claims["jti"] = uuid.New().String()
	// issuer
	claims["iss"] = issuer
	// expire
	claims["exp"] = expire
	claims["iat"] = time.Now().Unix()
	// custom claims
	for k, v := range customClaims {
		claims[k] = v
	}
	// sign token
	token := jwt.New(jwt.SigningMethodEdDSA)
	token.Claims = claims
	t, err := token.SignedString(keyPair.PrivateKey)
	return t, err
}

func (s *Jwtx) ParseToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// get issuer
		issuer, ok := token.Claims.(jwt.MapClaims)["iss"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid issuer")
		}
		// get key pair
		keyPair, ok := s.keyPairs[issuer]
		if !ok || keyPair == nil || keyPair.PublicKey == nil {
			return nil, fmt.Errorf("issuer %s not found", issuer)
		}

		return keyPair.PublicKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// token revoked
		ok, err := s.cache.Exists(fmt.Sprintf("jwt_rvk:%s", claims["jti"]))
		if err != nil {
			return nil, err
		}
		if ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}

func (s *Jwtx) RevokeToken(token string) error {
	claims, err := s.ParseToken(token)
	if err != nil {
		return err
	}
	jti, ok := claims["jti"].(string)
	if !ok || jti == "" {
		return fmt.Errorf("invalid jti")
	}
	expireSeconds, ok := claims["exp"].(int64)
	if !ok || expireSeconds == 0 {
		expireSeconds = 86400
	}
	return s.cache.Set(fmt.Sprintf("jwt_rvk:%s", jti), "1", time.Duration(expireSeconds)*time.Second)
}
