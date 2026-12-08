package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-document-workflow-engine/internal/workflow"
)

func main() {
	state, err := workflow.Transition(workflow.Draft, workflow.Submit)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("document state: %s\n", state)
}
