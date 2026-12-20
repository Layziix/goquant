// main package
package main

import (
	"fmt"
	"log"

	"github.com/layziix/goquant/circuit"
	"github.com/layziix/goquant/sim/statevector"
)

func main() {
	const numQubits int = 2

	c := circuit.New(numQubits) // new circuit with numQubits qubits.
	c = c.H(0).CNOT(0, 1)       // H gate on qubit 0, then CNOT on 0,1
	if err := c.Err(); err != nil {
		log.Fatal(err) // Access to errors if some happened during circuit creation
	}
	fmt.Println(c.Gates())

	result, err := statevector.Simulate(c)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result.Amplitudes())
	fmt.Println(result.Probabilities())
}
