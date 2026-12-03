package megaott

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestVivoAPKAuthRetry(t *testing.T) {
	r,err:=NewResolver(megaAPIBase,"fixture",false,"","","")
	if err!=nil{t.Fatal(err)}
	r.auth.Transport=roundTripFunc(func(q *http.Request)(*http.Response,error){
		w:=httptest.NewRecorder()
		w.Header().Set("Retry-After","3600")
		w.WriteHeader(http.StatusTooManyRequests)
		return w.Result(),nil
	})
	origin,err:=url.Parse("https://example.invalid")
	if err!=nil{t.Fatal(err)}
	p:=authSource{base:origin,client:r.auth,limited:func(header string){r.meta.backoff(time.Now(),header)}}
	if _,err=p.request(context.Background(),account{name:"fixture",password:"fixture"});!errors.Is(err,ErrOrigin){t.Fatal("temporary refusal not preserved")}
	if r.meta.requestDue(time.Now().Add(59*time.Minute)){t.Fatal("authentication Retry-After ignored")}
}
