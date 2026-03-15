package crypt

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

func AesEncrypt(orig string, key string) string {
	// 转成字节数组
	origData := []byte(orig)
	k := []byte(key)

	// 分组秘钥
	block, _ := aes.NewCipher(k)
	// 获取秘钥块的长度
	blockSize := block.BlockSize()
	// 补全码
	origData = PKCS7Padding(origData, blockSize)
	// 加密模式
	blockMode := cipher.NewCBCEncrypter(block, k[:blockSize])
	// 创建数组
	cryted := make([]byte, len(origData))
	// 加密
	blockMode.CryptBlocks(cryted, origData)

	return base64.StdEncoding.EncodeToString(cryted)

}

func AesDecrypt(cryted string, key string) (string, error) {
	// 转成字节数组
	crytedByte, err := base64.StdEncoding.DecodeString(cryted)
	if err != nil {
		return "", err
	}
	k := []byte(key)

	// 分组秘钥
	block, _ := aes.NewCipher(k)
	// 获取秘钥块的长度
	blockSize := block.BlockSize()
	// 加密模式
	blockMode := cipher.NewCBCDecrypter(block, k[:blockSize])
	// 创建数组
	orig := make([]byte, len(crytedByte))
	// 解密
	blockMode.CryptBlocks(orig, crytedByte)
	// 去补全码
	orig = PKCS7UnPadding(orig)
	return string(orig), nil
}

// 补码
func PKCS7Padding(ciphertext []byte, blocksize int) []byte {
	padding := blocksize - len(ciphertext)%blocksize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

// 去码
func PKCS7UnPadding(origData []byte) []byte {
	length := len(origData)
	unpadding := int(origData[length-1])
	return origData[:(length - unpadding)]
}

func SignCert(signData, privateKeyStr string) string {
	privateKey, err := LoadPrivateKey(privateKeyStr)
	if err != nil {
		fmt.Println("err1", err)
		return ""
	}
	hashs := crypto.SHA1
	h := hashs.New()
	h.Write([]byte(signData))
	signD, err := rsa.SignPKCS1v15(nil, privateKey, hashs, h.Sum(nil))
	if err != nil {
		fmt.Println("err2", err)
		return ""
	}
	return hex.EncodeToString(signD)
}

// 解密
func DecryptCert(signData, privateKeyStr string) (string, error) {
	privateKey, err := LoadPrivateKey(privateKeyStr)
	if err != nil {
		return "", err
	}
	signD, err := hex.DecodeString(strings.Replace(signData, "\n", "", -1))
	if err != nil {
		return "", err
	}
	s, err := rsa.DecryptPKCS1v15(nil, privateKey, signD)
	if err != nil {
		return "", err
	}
	return string(s), nil
}
func LoadPrivateKey(privateKeyStr string) (*rsa.PrivateKey, error) {
	var privateKey *rsa.PrivateKey
	buffer, err := base64.StdEncoding.DecodeString(privateKeyStr)
	if err != nil {
		return nil, err
	}
	keySpec, err := x509.ParsePKCS8PrivateKey(buffer)
	if err != nil {
		return nil, err
	}
	privateKey, ok := keySpec.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("invalid private key")
	}
	return privateKey, nil
}

// RSAVerify 公钥验证签名过程
func RSAVerify(data []byte, sign string, publicKey string) error {
	b, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil {
		return err
	}
	bytes1, err := hex.DecodeString(sign)
	if err != nil {
		return err
	}
	h := crypto.SHA1
	hashInstance := h.New()
	hashInstance.Write(data)
	hashed := hashInstance.Sum(nil)
	publicKeyInterface, err := x509.ParsePKIXPublicKey(b)
	if err != nil {
		return err
	}
	pk := publicKeyInterface.(*rsa.PublicKey)
	return rsa.VerifyPKCS1v15(pk, crypto.SHA1, hashed, bytes1)
}
