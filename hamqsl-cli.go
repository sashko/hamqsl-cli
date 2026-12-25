package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type Band struct {
	Name  string `xml:"name,attr"`
	Time  string `xml:"time,attr"`
	Value string `xml:",chardata"`
}

type Phenomenon struct {
	Name     string `xml:"name,attr"`
	Location string `xml:"location,attr"`
	Value    string `xml:",chardata"`
}

type Data struct {
	XMLName       xml.Name     `xml:"solardata"`
	Updated       string       `xml:"updated"`
	SolarFlux     string       `xml:"solarflux"`
	AIndex        string       `xml:"aindex"`
	KIndex        string       `xml:"kindex"`
	KIndexNT      string       `xml:"kindexnt"`
	XRay          string       `xml:"xray"`
	Sunspots      string       `xml:"sunspots"`
	HeliumLine    string       `xml:"heliumline"`
	ProtonFlux    string       `xml:"protonflux"`
	ElectronFlux  string       `xml:"electonflux"`
	Aurora        string       `xml:"aurora"`
	Normalization string       `xml:"normalization"`
	LatDegree     string       `xml:"latdegree"`
	SolarWind     string       `xml:"solarwind"`
	MagneticField string       `xml:"magneticfield"`
	HFConditions  []Band       `xml:"calculatedconditions>band"`
	VHFConditions []Phenomenon `xml:"calculatedvhfconditions>phenomenon"`
	GeomagField   string       `xml:"geomagfield"`
	SignalNoise   string       `xml:"signalnoise"`
	FOF2          string       `xml:"fof2"`
	MUFFactor     string       `xml:"muffactor"`
	MUF           string       `xml:"muf"`
}

type Solar struct {
	XMLName   xml.Name `xml:"solar"`
	SolarData []Data   `xml:"solardata"`
}

var solar Solar

func getHamqslXML() error {
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Get("https://www.hamqsl.com/solarxml.php")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return errors.New("Response code: " + fmt.Sprint(resp.StatusCode))
	}

	if err := xml.NewDecoder(resp.Body).Decode(&solar); err != nil {
		return err
	}
	if len(solar.SolarData) == 0 {
		return errors.New("no solar data in response")
	}
	return nil
}

func main() {
	err := getHamqslXML()
	if err != nil {
		fmt.Fprintln(os.Stderr, "hamqsl:", err)
		os.Exit(1)
	}

	const (
		green  = "\033[32m"
		yellow = "\033[33m"
		red    = "\033[31m"
		white  = "\033[37m"
		reset  = "\033[0m"
	)
	d := solar.SolarData[0]
	t := strings.TrimSpace
	cond := func(v string) string {
		switch t(v) {
		case "Good", "MID LAT AUR", "50MHz ES", "70MHz ES", "144MHz ES":
			return green + t(v)
		case "Fair", "High LAT AUR", "High MUF (2M only)", "High MUF":
			return yellow + t(v)
		}
		return red + t(v)
	}
	line := func(label, val string) { fmt.Println(white + label + green + val + reset) }
	bar := white + "------------------------" + reset

	fmt.Println(white + " Solar-Terrestrial Data" + reset)
	fmt.Println(bar)
	fmt.Println(yellow + "  " + t(d.Updated) + reset)
	fmt.Println(white + "SFI: " + green + d.SolarFlux + white + "   SN: " + green + d.Sunspots + reset)
	fmt.Println(white + "A: " + green + t(d.AIndex) + white + " K: " + green + t(d.KIndex) + reset)
	line("X-Ray: ", d.XRay)
	fmt.Println(white + "304A: " + green + d.HeliumLine + white + " @ SEM" + reset)
	line("Ptn Flx: ", d.ProtonFlux)
	line("Elc Flx: ", d.ElectronFlux)
	fmt.Println(white + "Aurora: " + green + t(d.Aurora) + white + "/n=" + green + d.Normalization + reset)
	fmt.Println(white + "Bz: " + yellow + t(d.MagneticField) + white + " SW: " + green + d.SolarWind + reset)
	fmt.Println(bar)

	fmt.Println(white + "      HF Conditions" + reset)
	fmt.Println(yellow + "Band        Day    Night" + reset)
	for i := 0; i < 4 && i+4 < len(d.HFConditions); i++ {
		day, night := d.HFConditions[i], d.HFConditions[i+4]
		fmt.Printf("%s%-10s  %s%*s%s%s\n", white, day.Name, cond(day.Value), max(0, 7-len(t(day.Value))), "", cond(night.Value), reset)
	}
	fmt.Println(bar)

	fmt.Println(white + "     VHF Conditions" + reset)
	fmt.Println(white + "Aur Lat   " + yellow + t(d.LatDegree) + "°" + reset)
	vhf := map[string]string{}
	for _, p := range d.VHFConditions {
		vhf[p.Location] = p.Value
	}
	for _, r := range [][2]string{{"Aurora", "northern_hemi"}, {"6m EsEU", "europe_6m"}, {"4m EsEU", "europe_4m"}, {"2m EsEU", "europe"}, {"2m EsNA", "north_america"}} {
		fmt.Printf("%s%-10s%s%s\n", white, r[0], cond(vhf[r[1]]), reset)
	}
	fmt.Println(bar)

	line("Geomag Field ", d.GeomagField)
	line("Sig Noise Lvl  ", d.SignalNoise)
	line("MUF US Boulder ", d.MUF)
	fmt.Println(bar)
	fmt.Println("\033[34m  http://www.n0nbh.com" + reset)
}
