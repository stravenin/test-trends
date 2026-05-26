package aggregator

type Bucket struct {
	StartUnix int64
	Counts    map[string]int64
}
