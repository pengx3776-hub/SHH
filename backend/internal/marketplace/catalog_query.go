package marketplace

import (
 "context"
 "database/sql"
 "errors"
 "strings"
)

type PublicProduct struct {
 ID, MerchantID, CategoryID, Title string
 PriceMinor, Stock int64
}

func SearchPublicProducts(ctx context.Context, db *sql.DB, q CatalogSearch) ([]PublicProduct, error) {
 if db == nil || q.Limit < 1 || q.Limit > 100 || q.Offset < 0 || q.Offset > 100000 || len(q.Keyword)>400 {
  return nil, errors.New("invalid catalog search")
 }
 rows, err := db.QueryContext(ctx, `SELECT p.id,p.merchant_id,p.category_id,p.title,p.price_minor,p.stock
 FROM marketplace_products p JOIN marketplace_merchants m ON m.id=p.merchant_id
 WHERE p.status='published' AND m.status='approved'
 AND ($1='' OR p.category_id=$1)
 AND ($2='' OR strpos(lower(p.title),lower($2))>0)
 ORDER BY p.id LIMIT $3 OFFSET $4`, strings.TrimSpace(q.CategoryID),strings.TrimSpace(q.Keyword),q.Limit,q.Offset)
 if err != nil { return nil, err }
 defer rows.Close()
 products := make([]PublicProduct,0)
 for rows.Next() {
  var p PublicProduct
  if err := rows.Scan(&p.ID,&p.MerchantID,&p.CategoryID,&p.Title,&p.PriceMinor,&p.Stock); err != nil { return nil,err }
  products=append(products,p)
 }
 if err:=rows.Err(); err!=nil { return nil,err }
 return products,nil
}
