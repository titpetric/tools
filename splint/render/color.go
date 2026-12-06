package render

const (
	colorReset     = "\033[0m"
	colorSeparator = "\033[38;5;238m"
	colorHeader    = "\033[38;5;146m"
	colorAmber     = "\033[38;5;214m"
	colorGreen     = "\033[38;5;114m"
	colorTeal      = "\033[38;5;72m"
	colorGrey      = "\033[38;5;245m"
	colorRed       = "\033[38;5;167m"

	colorSymbol = "\033[38;5;141m"

	colorSection = "\033[1;38;5;220m"
)

func paint(value, color string) string {
	if color == "" || value == "" {
		return value
	}
	return color + value + colorReset
}
