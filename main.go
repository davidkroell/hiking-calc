package main

import (
	"math"
	"strconv"
	"syscall/js"
)

func getFloat(doc js.Value, id string) float64 {
	val := doc.Call("getElementById", id).Get("value").String()
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0
	}
	return f
}

func setText(doc js.Value, id string, value string) {
	doc.Call("getElementById", id).Set("textContent", value)
}

func update(this js.Value, args []js.Value) any {
	doc := js.Global().Get("document")

	distance := getFloat(doc, "distance_kilometers")
	elevation := getFloat(doc, "elevation_gain")

	breakMin := getFloat(doc, "break_minute_per_hour")
	elevRate := getFloat(doc, "elev_gain_meters_per_hour")
	distRate := getFloat(doc, "distance_km_per_hour")

	// ---- calculation ----

	elevTime := elevation / elevRate
	distTime := distance / distRate

	hikingTime := math.Max(elevTime, distTime) + 0.5*math.Min(elevTime, distTime)

	totalTime := hikingTime * (1 + breakMin/60)

	setText(doc, "hiking_time", format(hikingTime))
	setText(doc, "total_time", format(totalTime))

	return nil
}

func format(hours float64) string {
	h := int(hours)
	m := int(math.Round((hours - float64(h)) * 60))
	return strconv.Itoa(h) + "h " + strconv.Itoa(m) + "m"
}

func main() {
	doc := js.Global().Get("document")

	updateFn := js.FuncOf(update)

	ids := []string{
		"distance_kilometers",
		"elevation_gain",
		"break_minute_per_hour",
		"elev_gain_meters_per_hour",
		"distance_km_per_hour",
	}

	for _, id := range ids {
		el := doc.Call("getElementById", id)
		el.Call("addEventListener", "input", updateFn)
	}

	updateFn.Invoke(js.Null())

	select {}
}
