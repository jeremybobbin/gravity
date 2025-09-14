module options-n

go 1.18

replace polygon => ./polygon

replace mickey => ./mickey

require (
	mickey v0.0.0-00010101000000-000000000000
	polygon v0.0.0-00010101000000-000000000000
)

require github.com/google/btree v1.1.3 // indirect
