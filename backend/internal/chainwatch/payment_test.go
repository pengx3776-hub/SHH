package chainwatch

import (
    "context"
    "testing"
)

func TestRecordFinalizedPaymentRequiresDatabase(t *testing.T) {
    err:=RecordFinalizedPayment(context.Background(),nil,PaymentLog{},1)
    if err==nil { t.Fatal("expected nil database error") }
}

func TestRecordFinalizedPaymentRejectsUnfinalizedLog(t *testing.T) {
    event:=PaymentLog{ChainID:1,TxHash:make([]byte,32),LogIndex:0,BlockHash:make([]byte,32),OrderID:"00000000-0000-4000-8000-000000000001",TokenAddress:make([]byte,20),Amount:"100",Confirmations:1}
    err:=RecordFinalizedPayment(context.Background(),nil,event,12)
    if err==nil { t.Fatal("expected finality rejection before DB access") }
}
