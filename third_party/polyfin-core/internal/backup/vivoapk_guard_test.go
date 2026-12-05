package backup

import (
 "errors"
 "io"
 "log/slog"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// A shared database must never invoke pg_dump or pg_restore, even if a
// settings change or a forged internal plan tries to re-enable them.
func TestVivoAPKSharedDatabaseBackupGuard(t *testing.T){
 dir:=t.TempDir()
 unavailable:=filepath.Join(dir,"must-not-execute")
 s:=New(Config{Disabled:true,Folder:func()string{return dir},SetupFolder:dir,PgDump:unavailable,PgRestore:unavailable,Logger:slog.New(slog.NewTextHandler(io.Discard,nil))})
 if s.Available()||s.Dir()!=""{t.Fatal("shared database backups available")}
 if e:=s.Run(t.Context());!errors.Is(e,ErrOff){t.Fatalf("backup not refused: %v",e)}
 if _,_,e:=s.dump(t.Context(),dir,time.Now(),"");!errors.Is(e,ErrOff){t.Fatal("direct dump not refused")}
 if _,e:=s.PrepareSetupUpload(t.Context(),"fixture.dump",strings.NewReader("fixture"));!errors.Is(e,ErrOff){t.Fatal("setup restore not refused")}
 if e:=s.StartSetup(t.Context(),"fixture",true);!errors.Is(e,ErrOff){t.Fatal("restore scheduling not refused")}
 if e:=s.Restore(t.Context(),Plan{});!errors.Is(e,ErrOff){t.Fatal("restore not refused")}
 if e:=s.restore(t.Context(),Plan{});!errors.Is(e,ErrOff){t.Fatal("internal restore not refused")}
}
