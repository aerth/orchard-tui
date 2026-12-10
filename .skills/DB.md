# database

- the Orchard conversation store is a chat_messages table in $ORCHARD_DB sqlite db.
- uses latest gorm with generics (gorm.G[T](db).Where("...").First(ctx))
- has no 'id' column, must use order created_by timestamp, or specific message_id uuid.
