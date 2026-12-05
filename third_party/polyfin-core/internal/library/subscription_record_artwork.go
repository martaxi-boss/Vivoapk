package library

import (
	"encoding/json"
	"strings"

	"github.com/moodiness/polyfin/internal/accounts"
	"github.com/moodiness/polyfin/internal/addons"
	"github.com/moodiness/polyfin/internal/iptv"
)

// Derived native item records are not a second catalogue. Their persisted
// preview URLs must nevertheless use the same private artwork protection.
func privateRecordSource(key string) (accounts.ID,bool) {
	_,tail,ok:=strings.Cut(key,"|")
	if !ok{return accounts.ID{},false}
	if id,ok:=strings.CutPrefix(tail,iptv.IDPrefix);ok{
		source,_,ok:=strings.Cut(id,":")
		if !ok{return accounts.ID{},false}
		parsed,err:=accounts.ParseID(source)
		return parsed,err==nil&&addons.SubscriptionSourceID(parsed)
	}
	source,_,ok:=strings.Cut(tail,"|")
	if !ok{return accounts.ID{},false}
	parsed,err:=accounts.ParseID(source)
	return parsed,err==nil&&addons.SubscriptionSourceID(parsed)
}

func recordArtworkFingerprint(key,data string)string{
	if _,private:=privateRecordSource(key);private{return "sealed-record-v1\x00"+data}
	return data
}

func transformRecordArtwork(r *record, transform func(string)(string,error))error{
	fields:=[]*string{&r.Poster}
	if r.Meta!=nil{
		m:=r.Meta
		fields=append(fields,&m.Poster,&m.Background,&m.Logo,&m.LandscapePoster)
		for i:=range m.Videos{fields=append(fields,&m.Videos[i].Thumbnail)}
		if m.Extras!=nil{
			for number,url:=range m.Extras.SeasonPosterByNumber{
				changed,err:=transform(url);if err!=nil{return err}
				m.Extras.SeasonPosterByNumber[number]=changed
			}
			for i:=range m.Extras.SeasonPosters{fields=append(fields,&m.Extras.SeasonPosters[i])}
		}
	}
	if r.Video!=nil{fields=append(fields,&r.Video.Thumbnail)}
	for _,field:=range fields{
		changed,err:=transform(*field);if err!=nil{return err}
		*field=changed
	}
	return nil
}

func(s *Service) sealRecordColumns(keys,data []string)error{
	for i,key:=range keys{
		source,private:=privateRecordSource(key)
		if !private{continue}
		var r record
		if err:=json.Unmarshal([]byte(data[i]),&r);err!=nil{return err}
		if err:=transformRecordArtwork(&r,func(url string)(string,error){
			if url==""||strings.HasPrefix(url,addons.GuideArtworkPrefix){return url,nil}
			return s.addons.SealGuideArtwork(source,url)
		});err!=nil{return err}
		encoded,err:=json.Marshal(r);if err!=nil{return err}
		data[i]=string(encoded)
	}
	return nil
}

func(s *Service) openRecordArtwork(r *record){
	if _,private:=privateRecordSource(r.Key);!private{return}
	_ = transformRecordArtwork(r,func(url string)(string,error){
		if !strings.HasPrefix(url,addons.GuideArtworkPrefix){return url,nil}
		return s.addons.OpenAddress(url),nil
	})
}
