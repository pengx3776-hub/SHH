package auth

import (
 "context"
 "crypto/rand"
 "database/sql"
 "encoding/hex"
 "os"
 "sync"
 "sync/atomic"
 "testing"
 "time"

 _ "github.com/jackc/pgx/v5/stdlib"
 "github.com/pengx3776-hub/SHH/backend/internal/migrations"
)

// This test runs against the ephemeral PostgreSQL service in GitHub Actions.
// Local runs skip unless SHH_TEST_DATABASE_URL is explicitly configured.
func TestPostgresChallengeStoreIntegrationSingleUse(t *testing.T) {
 dsn:=os.Getenv("SHH_TEST_DATABASE_URL")
 if dsn=="" { t.Skip("SHH_TEST_DATABASE_URL is not configured") }
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
 defer cancel()
 db,err:=sql.Open("pgx",dsn)
 if err!=nil { t.Fatal(err) }
 defer db.Close()
 if err=db.PingContext(ctx); err!=nil { t.Fatal(err) }
 if err=(migrations.Runner{DB:db}).Apply(ctx); err!=nil { t.Fatalf("apply migrations: %v",err) }
 var raw [24]byte
 if _,err=rand.Read(raw[:]); err!=nil { t.Fatal(err) }
 nonce:=hex.EncodeToString(raw[:])
 now:=time.Now().UTC().Truncate(time.Microsecond)
 challenge:=Challenge{Domain:"localhost",URI:"https://localhost/login",Address:"0x1111111111111111111111111111111111111111",ChainID:97,Nonce:nonce,IssuedAt:now,ExpiresAt:now.Add(5*time.Minute)}
 store:=PostgresChallengeStore{DB:db}
 if err=store.Save(challenge); err!=nil { t.Fatalf("save challenge: %v",err) }
 if _,err=store.Consume(nonce,"attacker.example",challenge.URI,challenge.Address,challenge.ChainID,now.Add(time.Second)); err==nil { t.Fatal("mismatched domain consumed challenge") }
 var successes atomic.Int32
 var wg sync.WaitGroup
 for i:=0;i<2;i++ {
  wg.Add(1)
  go func(){ defer wg.Done(); if _,e:=store.Consume(nonce,challenge.Domain,challenge.URI,challenge.Address,challenge.ChainID,now.Add(time.Second)); e==nil { successes.Add(1) } }()
 }
 wg.Wait()
 if got:=successes.Load(); got!=1 { t.Fatalf("expected exactly one successful concurrent consume, got %d",got) }
 if _,err=store.Consume(nonce,challenge.Domain,challenge.URI,challenge.Address,challenge.ChainID,now.Add(2*time.Second)); err==nil { t.Fatal("replayed challenge accepted") }
}
