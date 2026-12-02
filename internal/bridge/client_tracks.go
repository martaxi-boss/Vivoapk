// The ranking and choice codec is reused from Polyfin in clientprefs.
// Keep track preferences inside the existing per-subscription state;
// retain only languages/flags, never a provider URL or stream index.
package bridge

import(
 "net/http"
 "strings"

 "github.com/martaxi-boss/Vivoapk/internal/clientprefs"
)

type trackReport struct{title string;streams []clientprefs.MediaStream}
func validTrackChoice(c clientprefs.TrackChoice)bool{
 if c.Empty(){return false}
 for _,v:=range []string{c.AudioLanguage,c.AudioVariant,c.Subtitle.Language}{
  if len(v)>64||strings.ContainsAny(v,"\x00\r\n"){return false}
 }
 return (c.AudioLanguage!=""||c.AudioVariant=="")&&(c.AudioVariant==""||clientprefs.AudioVariantOffered(c.AudioVariant))&&(!c.Subtitle.Off||c.Subtitle.Language=="")
}
func(b *Bridge) trackTitle(r *http.Request,s *session,x catalogItem)string{
 switch x.kind{
 case "Movie":return x.id
 case "Episode":
  if d,c,e:=b.resolveChild(r,s,x.id);e==nil&&!c.season{return d.root.id}
 }
 return ""
}
func(s *userStateStore) trackPreferences(scope,title string)clientprefs.TrackPreferences{
 s.mu.Lock();defer s.mu.Unlock()
 state,e:=s.loadLocked(scope)
 c:=clientprefs.DefaultConfiguration()
 if e==nil&&state.Configuration!=nil{c=*state.Configuration}
 return clientprefs.NewTrackPreferences(c,state.Tracks[title])
}
func trackStreams(a *analysis,subs *subtitleSet)[]clientprefs.MediaStream{
 out:=make([]clientprefs.MediaStream,0,len(a.Streams))
 for _,st:=range a.Streams{
  if st.Type!="audio"||st.Index<0{continue}
  language:=subtitleLanguage(st)
  title:=strings.ToValidUTF8(st.Tags.Title,"");if len(title)>1024{title=strings.ToValidUTF8(title[:1024],"")}
  out=append(out,clientprefs.MediaStream{Index:st.Index,Type:"Audio",Language:language,Title:title,IsDefault:st.Disposition.Default==1})
 }
 if subs!=nil{
  for _,o:=range subs.offers{
   // These are all original embedded tracks, even when delivered via
   // a generated external endpoint; no downloaded addon subtitles.
   out=append(out,clientprefs.MediaStream{Index:o.index,Type:"Subtitle",Language:o.language,Title:o.title,IsDefault:o.isDefault,IsForced:o.forced,IsHearingImpaired:o.hearingImpaired,IsTextSubtitleStream:o.text})
  }
 }
 return out
}
func makeTrackReport(title string,streams []clientprefs.MediaStream)*trackReport{
 if !validID(title)||len(streams)==0{return nil}
 return &trackReport{title:title,streams:streams}
}
func(s *userStateStore) rememberTracks(scope string,report *trackReport,audio,subtitle *int){
 if subtitle!=nil&&*subtitle < -1{subtitle=nil}
 if report==nil||audio==nil&&subtitle==nil{return}
 s.mu.Lock();defer s.mu.Unlock()
 v,e:=s.loadLocked(scope);if e!=nil{return}
 c:=clientprefs.DefaultConfiguration();if v.Configuration!=nil{c=*v.Configuration}
 previous:=v.Tracks[report.title]
 choice:=clientprefs.NewTrackPreferences(c,previous).Chosen(report.streams,audio,subtitle)
 if choice==previous||!choice.Empty()&&!validTrackChoice(choice){return}
 next:=make(map[string]clientprefs.TrackChoice,len(v.Tracks)+1)
 for id,stored:=range v.Tracks{next[id]=stored}
 if choice.Empty(){delete(next,report.title)}else{next[report.title]=choice}
 if len(next)>maxStateMarks{return}
 v.Tracks=next
 // A full state record rejects the change without removing history or
 // preferences. It does not interrupt the authorized stream.
 _=s.saveLocked(scope,v)
}

// Rank one prospective subtitle for an already negotiated finite
// transcode. This is only a request to verify it: unlocated/unreadable
// tracks are never advertised just because their codec is burnable.
// Keep Direct Play ahead of optional burning and honor explicit choices.
func preferredBurnCandidate(prefs clientprefs.TrackPreferences,a *analysis,ext string,profile *deviceProfile,audio *int,caps videoConversionCaps)*int{
 if a==nil||a.fileSize<=0||!vodFileExtension(ext)||!caps.h264{return nil}
 candidates:=&subtitleSet{}
 for _,st:=range a.Streams{
  if st.Type!="subtitle"||st.Index<0{continue}
  method,format:=indexedSubtitleDelivery(profile,st,true)
  if method==""&&indexedBurnFormat(st,caps)==""&&!inBandPictureBurn(st,caps){continue}
  candidates.offers=append(candidates.offers,offerOf(st,method,format))
 }
 chosen:=prefs.Subtitle(trackStreams(a,candidates),audio)
 if selectedSubtitleIndex(chosen)<0{return nil}
 return chosen
}
