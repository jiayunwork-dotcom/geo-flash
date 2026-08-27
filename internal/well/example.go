package well

import "encoding/json"

func ExampleWell180C() Document {
	return Document{
		Name:              "well-180c",
		WellheadEnthalpy:  725.0,
		TotalMassFlow:     50.0,
		SeparatorPressure: 0.2,
		ClampQuality:      false,
	}
}

func MarshalExample() ([]byte, error) {
	return json.MarshalIndent(ExampleWell180C(), "", "  ")
}

func Build(enthalpy, flow, pressure float64) Document {
	return Document{
		Name:              "synthetic",
		WellheadEnthalpy:  enthalpy,
		TotalMassFlow:     flow,
		SeparatorPressure: pressure,
		ClampQuality:      false,
	}
}
