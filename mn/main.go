package main

import (
	"fmt"
	"strings"
)

func main() {
	paramsLen := 0
	params := make([]string, 0)
	qb := strings.Builder{}
	x := "Q"
	description := (*string)(nil)
	lm := &x
	title := &x
	qb.WriteString("UPDATE collections SET ")
	if description != nil {
		paramsLen++
		params = append(params, *description)
		qb.WriteString(fmt.Sprintf("description = $%d", paramsLen))
	}
	if lm != nil {
		if paramsLen > 0 {
			qb.WriteString(",")
		}
		paramsLen++
		params = append(params, *lm)
		qb.WriteString(fmt.Sprintf("learning_method = $%d", paramsLen))
	}
	if title != nil {
		if paramsLen > 0 {
			qb.WriteString(",")
		}
		paramsLen++
		params = append(params, *title)
		qb.WriteString(fmt.Sprintf("title = $%d", paramsLen))
	}
	q := qb.String()
	fmt.Println(q)

}
