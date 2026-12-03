package playback

import (
 "encoding/base64"
 "strings"
 "testing"
)
func TestVivoAPKSealedHLSLink(t *testing.T){
 s:=NewSigner([]byte("fixture-32-byte-signing-key-only!"))
 target:="https://private.example/live/user/password/stream.m3u8"
 a:=s.SealLink("grant-a",target)
 if a==""||a==s.SealLink("grant-a",target){t.Fatal("missing or deterministic encryption")}
 raw,e:=base64.RawURLEncoding.DecodeString(a)
 if e!=nil||strings.Contains(string(raw),"private.example")||strings.Contains(string(raw),"password"){t.Fatal("plaintext leaked")}
 if got,e:=s.OpenLink("grant-a",a);e!=nil||got!=target{t.Fatal("sealed HLS target not recovered")}
 if _,e=s.OpenLink("grant-b",a);e==nil{t.Fatal("different grant accepted")}
 raw[len(raw)-1]^=1
 if _,e=s.OpenLink("grant-a",base64.RawURLEncoding.EncodeToString(raw));e==nil{t.Fatal("tampered target accepted")}
}
