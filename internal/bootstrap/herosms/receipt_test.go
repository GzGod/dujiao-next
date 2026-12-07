package herosms

import (
	"testing"
	"time"

	fulfillment "github.com/dujiao-next/internal/modules/fulfillment/domain"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestReceiptScopesDeliveryAndIgnoresRepeat(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&Activation{}, &fulfillment.Fulfillment{}); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		"create table orders(id integer primary key,parent_id integer,status text,paid_at datetime,updated_at datetime,deleted_at datetime)",
		"create table order_items(order_id integer,product_id integer,deleted_at datetime)",
		"create table products(id integer,slug text)",
		"insert into orders(id,parent_id,status,paid_at) values(1,null,'fulfilling',CURRENT_TIMESTAMP),(2,1,'fulfilling',CURRENT_TIMESTAMP),(3,1,'fulfilling',CURRENT_TIMESTAMP)",
		"insert into products values(1,'openai-us-physical-sms'),(2,'other')",
		"insert into order_items values(2,1,null),(3,2,null)",
	} {
		if err = db.Exec(stmt).Error; err != nil {
			t.Fatal(err)
		}
	}
	a := Activation{OrderID: 1, Attempt: 1, Status: "waiting"}
	if err = db.Create(&a).Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = recordReceipt(db, &a, "test", time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	var fs []fulfillment.Fulfillment
	if err = db.Find(&fs).Error; err != nil || len(fs) != 1 || fs[0].OrderID != 2 || fs[0].Type != "auto" || fs[0].Payload != "" {
		t.Fatalf("unexpected receipt count=%d err=%v", len(fs), err)
	}
	var statuses []string
	if err = db.Table("orders").Order("id").Pluck("status", &statuses).Error; err != nil {
		t.Fatal(err)
	}
	if statuses[0] != "partially_delivered" || statuses[1] != "delivered" || statuses[2] != "fulfilling" {
		t.Fatalf("unexpected statuses %v", statuses)
	}
}
