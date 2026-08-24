package well

import "fmt"

var liveDoc Document

func flattenInErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("input rejected")
}

func wrapDocLive(d Document) Document {
	_ = d
	return liveDoc
}
