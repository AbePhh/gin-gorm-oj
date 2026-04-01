package helper

import (
	"crypto/md5"
	"crypto/tls"
	"fmt"
	"io/ioutil"
	"math/rand"
	"net/smtp"
	"os"
	"strconv"
	"time"

	"github.com/AbePhh/gin-gorm-oj/define"
	"github.com/AbePhh/gin-gorm-oj/models"
	"github.com/dgrijalva/jwt-go"
	"github.com/jordan-wright/email"
	uuid "github.com/satori/go.uuid"
)

func GetMd5(str string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(str)))
}

type UserClaims struct {
	Name     string `json:"name"`
	Identity string `json:"identity"`
	IsAdmin  int    `json:"is_admin"`
	jwt.StandardClaims
}

var mykey = []byte("AbePhh-2003")

// 生成jwt token
func GenerateToken(identity, name string, isAdmin int) (string, error) {
	claim := &UserClaims{
		Identity: identity,
		Name:     name,
		IsAdmin:  isAdmin,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(3 * time.Hour).Unix(), // 24小时过期
			Issuer:    "gin-gorm-oj",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	signed, err := token.SignedString(mykey)
	if err != nil {
		return "", err
	}
	return signed, nil
}

// 解析 token
func ParseWith(tokenstring string) (*UserClaims, error) {
	claim := &UserClaims{}
	claims, err := jwt.ParseWithClaims(tokenstring, claim, func(t *jwt.Token) (interface{}, error) {
		return mykey, nil
	})
	if err != nil {
		return nil, err
	}
	if !claims.Valid {
		return nil, fmt.Errorf("Analyse token Error : %v", err)
	}
	return claim, err
}

// 邮箱发送验证码
func SendMessage(mail, msg string) error {
	e := email.NewEmail()
	e.From = "GET <zhb2528637269@163.com>"
	e.To = []string{mail}
	e.Subject = "验证码已送达，请查收！"

	e.HTML = []byte("<b>" + msg + "</b>")
	//err := e.Send("smtp.163.com:587", smtp.PlainAuth("", "zhb2528637269@163.com", "SErSScGPCmawRsNB", "smtp.163.com"))
	return e.SendWithTLS("smtp.163.com:465",
		smtp.PlainAuth("", "zhb2528637269@163.com", "SErSScGPCmawRsNB", "smtp.163.com"),
		&tls.Config{InsecureSkipVerify: true, ServerName: "smtp.163.com"})

}

// 生成验证码
func GenerateRandom() string {
	s := ""
	for i := 0; i < 6; i++ {
		s = s + strconv.Itoa(rand.Intn(10))
	}
	return s
}

// 生成UUID identity唯一标识
func GetUUID() string {
	return uuid.NewV4().String()
}

// 获取Redis数据
func GetCode(mail string) (string, error) {
	str, err := models.RDB.Get(mail).Result()
	if err != nil {
		fmt.Println("Get Code Error" + err.Error())
	}
	return str, err
}

// CheckGoCodeValid
// 检查golang代码的合法性
func CheckGoCodeValid(path string) (bool, error) {
	b, err := ioutil.ReadFile(path)
	if err != nil {
		return false, err
	}
	code := string(b)
	for i := 0; i < len(code)-6; i++ {
		if code[i:i+6] == "import" {
			var flag byte
			for i = i + 7; i < len(code); i++ {
				if code[i] == ' ' {
					continue
				}
				flag = code[i]
				break
			}
			if flag == '(' {
				for i = i + 1; i < len(code); i++ {
					if code[i] == ')' {
						break
					}
					if code[i] == '"' {
						t := ""
						for i = i + 1; i < len(code); i++ {
							if code[i] == '"' {
								break
							}
							t += string(code[i])
						}

						if _, ok := define.ValidGolangPackageMap[t]; !ok {
							return false, nil
						}
					}
				}
			} else if flag == '"' {
				t := ""
				for i = i + 1; i < len(code); i++ {
					if code[i] == '"' {
						break
					}
					t += string(code[i])
				}
				if _, ok := define.ValidGolangPackageMap[t]; !ok {
					return false, nil
				}
			}
		}
	}
	return true, nil
}

func ToTime(num int64) time.Time {
	return time.Unix(num, 0)
}

// CodeSave
// 保存代码
func CodeSave(code []byte) (string, error) {
	dirName := "code/" + GetUUID()
	path := dirName + "/main.go"
	err := os.Mkdir(dirName, 0777)
	if err != nil {
		return "", err
	}
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	f.Write(code)
	defer f.Close()
	return path, nil
}
