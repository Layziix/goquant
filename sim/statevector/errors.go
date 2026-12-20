package statevector

import "errors"

var (
	// ErrQubitCount is returned when a state is created with too few or too many qubits.
	ErrQubitCount = errors.New("invalid number of qubits")
	// ErrQubitOutOfRange is returned when a gate targets a qubit the state does not have.
	ErrQubitOutOfRange = errors.New("qubit index out of range")
	// ErrUnsupportedGate is returned for gate types this backend cannot apply.
	ErrUnsupportedGate = errors.New("unsupported gate")
	// ErrDuplicateQubit is returned when a gate uses the same qubit twice, like CNOT(1, 1).
	ErrDuplicateQubit = errors.New("qubit used twice in one gate")
)
