package prose

type Finding struct {
	Skeleton string
	Phrase   string
	File     string
	Line     int

	Count    int
	Baseline int

	Ratio  float64
	Absent bool

	Score float64
}
