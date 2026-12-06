package httpext

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/nbvghost/dandelion/constrain"
	"github.com/nbvghost/dandelion/library/dao"
	"github.com/nbvghost/dandelion/library/environments"
	"github.com/nbvghost/dandelion/server/redis"
	"github.com/nbvghost/tool/encryption"
)

const SessionExpiration = time.Duration(30) * time.Minute

func WriteSession(context constrain.IContext, sessionID dao.PrimaryKey) error {
	//expiration := time.Duration(30) * time.Minute
	err := context.Redis().Set(context, redis.NewTokenKey(context.Token()), &Session{
		ID:    fmt.Sprintf("%d", sessionID),
		Token: context.Token(),
	}, SessionExpiration)
	if err != nil {
		return err
	}
	return nil
}
func ReadSession(context context.Context, redisClient constrain.IRedis, token string) (Session, error) {
	var se Session
	se.Token = token
	var sessionText string
	sessionText, _ = redisClient.GetEx(context, redis.NewTokenKey(token), time.Minute*30)
	if sessionText != "" {
		if err := json.Unmarshal([]byte(sessionText), &se); err != nil {
			return se, err
		}
	}
	return se, nil
}

func SetSession(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", MaxAge: 15 * 60 * 60})
}
func CreateSessionToken() string {
	return encryption.CipherEncrypter(encryption.NewSecretKey(fmt.Sprintf("%d", time.Now().UnixNano())), fmt.Sprintf("%s", time.Now().Format("2006-01-02 15:04:05")))
}
func SetSessionToken(w http.ResponseWriter, r *http.Request) string {
	var err error
	var cookie *http.Cookie
	var token string

	cookie, err = r.Cookie("token")
	if err != nil || strings.EqualFold(cookie.Value, "") {
		token = r.Header.Get("X-Token")
		if len(token) == 0 {
			token = CreateSessionToken()
			/*if environments.Release() {
				http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", Expires: time.Now().Add(time.Hour * 23), SameSite: http.SameSiteNoneMode, Secure: true})
			} else {
				http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", Expires: time.Now().Add(time.Hour * 23), SameSite: http.SameSiteNoneMode})
			}*/
			//http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", Expires: time.Now().Add(time.Hour * 23), SameSite: http.SameSiteNoneMode, Secure: true})
			if environments.Release() {
				//http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", MaxAge: 15 * 60 * 60})
				SetSession(w, token)
			} else {
				//http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", Expires: time.Now().Add(time.Hour * 24 * 15), Secure: false, SameSite: http.SameSiteNoneMode})
				//http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", MaxAge: 15 * 60 * 60})
				SetSession(w, token)
			}
			//http.SetCookie(w, &http.Cookie{Name: "token", Value: token, Path: "/", Expires: time.Now().Add(time.Hour * 24)})
		}
	} else {
		token = cookie.Value
	}
	return token
}
