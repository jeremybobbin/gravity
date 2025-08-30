module options-n

go 1.21.0

require github.com/jeremybobbin/money/polygon v0.0.0-00010101000000-000000000000

require (
	github.com/google/btree v1.1.2 // indirect
	github.com/jeremybobbin/money/polygon/aggregates v0.0.0-00010101000000-000000000000 // indirect
	github.com/jeremybobbin/money/polygon/currency v0.0.0-00010101000000-000000000000 // indirect
	github.com/jeremybobbin/money/polygon/options v0.0.0-00010101000000-000000000000 // indirect
)

replace github.com/jeremybobbin/money/polygon/stocks => ../polygon/stocks

replace github.com/jeremybobbin/money/polygon/options => ../polygon/options

replace github.com/jeremybobbin/money/polygon/currency => ../polygon/currency

replace github.com/jeremybobbin/money/polygon/aggregates => ../polygon/aggregates

replace github.com/jeremybobbin/money/polygon => ../polygon
