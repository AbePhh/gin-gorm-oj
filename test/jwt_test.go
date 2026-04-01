package test

import (
	"fmt"
	"testing"

	"github.com/dgrijalva/jwt-go"
)

type Claims struct {
	Name     string `json:"name"`
	Identity string `json:"identity"`
	jwt.StandardClaims
}

var mykey = []byte("AbePhh-2003")

func TestGenerateJwt(t *testing.T) {
	claim := &Claims{
		Identity: "user_1",
		Name:     "GET",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	signed, err := token.SignedString(mykey)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(signed)
}

func TestParseWith(t *testing.T) {
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJuYW1lIjoiR0VUIiwiaWRlbnRpdHkiOiJ1c2VyXzEifQ.r8kSoZFYi86f9Dht-2_Y46GW99IbfHm2svWWGoKZIkU"
	claim := &Claims{}
	claims, err := jwt.ParseWithClaims(token, claim, func(t *jwt.Token) (interface{}, error) {
		return mykey, nil
	})
	if err != nil {
		t.Fatal("测试错误：  " + err.Error())
	}
	if claims.Valid {
		fmt.Println(claim)
	}
}
