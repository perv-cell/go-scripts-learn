package main

import (
	"encoding/csv"
	"encoding/xml"
	"io"
	"os"
	"strconv"
	"strings"
)

func ConvertEmployees(outCSV io.Writer, inXML io.Reader) error {
	strForCSV := make([]string, 5)
	csvWriter := csv.NewWriter(outCSV)
	var organiz organization
	textXML, err := io.ReadAll(inXML)
	if err != nil {
		return err
	}
	err = xml.Unmarshal(textXML, &organiz)
	if err != nil {
		return err
	}
	for _, dep := range organiz.departments {
		code := dep.Code
		for _, empl := range dep.Employees {
			strForCSV[0] = strconv.Itoa(empl.Id)
			strForCSV[1] = empl.Name
			strForCSV[2] = empl.City
			strForCSV[3] = code
			strForCSV[4] = strconv.Itoa(empl.Salary)
			csvWriter.Write(strForCSV)
		}
	}

	return nil
}

type organization struct {
	Name        xml.Name     `xml:"organization"`
	departments []department `xml:"department"`
}
type department struct {
	Code      string     `xml:"code"`
	Employees []employee `xml:employees>employee`
}
type employee struct {
	Id     int    `xml:"attr"`
	Name   string `xml:name`
	City   string `xml:"city"`
	Salary int    `xml:"salary"`
}

func main() {
	src := `<organization>
    <department>
        <code>hr</code>
        <employees>
            <employee id="11">
                <name>Дарья</name>
                <city>Самара</city>
                <salary>70</salary>
            </employee>
            <employee id="12">
                <name>Борис</name>
                <city>Самара</city>
                <salary>78</salary>
            </employee>
        </employees>
    </department>
    <department>
        <code>it</code>
        <employees>
            <employee id="21">
                <name>Елена</name>
                <city>Самара</city>
                <salary>84</salary>
            </employee>
        </employees>
    </department>
</organization>`

	in := strings.NewReader(src)
	out := os.Stdout
	ConvertEmployees(out, in)
	/*
		id,name,city,department,salary
		11,Дарья,Самара,hr,70
		12,Борис,Самара,hr,78
		21,Елена,Самара,it,84
	*/
}
