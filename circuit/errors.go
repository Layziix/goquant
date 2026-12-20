package circuit

import "errors"

var (
	// ErrQubitCount is returned for a circuit with fewer than 1 qubit or more than MaxQubit.
	ErrQubitCount = errors.New("invalid number of qubits")
	// ErrInvalidQubit is returned when a gate uses a qubit index outside the circuit.
	ErrInvalidQubit = errors.New("qubit index out of range")
	// ErrDuplicateQubit is returned when a gate uses the same qubit twice, like CNOT(1, 1).
	ErrDuplicateQubit = errors.New("qubit used twice in one gate")
)
