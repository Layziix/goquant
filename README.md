# GoQuant

[![CI](https://github.com/Layziix/GoQuant/actions/workflows/ci.yml/badge.svg)](https://github.com/Layziix/GoQuant/actions/workflows/ci.yml)
![Go version](https://img.shields.io/github/go-mod/go-version/Layziix/GoQuant)
[![License](https://img.shields.io/github/license/Layziix/GoQuant)](LICENSE)

A quantum circuit simulator in pure Go, inspired by Qiskit. I am building it to learn Go in depth.

> **Work in progress.** There is no tagged release yet, and the API can still change.

## Quick start

```bash
go get github.com/layziix/goquant@main
```

This program entangles two qubits in a Bell state:

```go
package main

import (
	"fmt"
	"log"

	"github.com/layziix/goquant/circuit"
	"github.com/layziix/goquant/sim/statevector"
)

func main() {
	bell := circuit.New(2).H(0).CNOT(0, 1)

	state, err := statevector.Simulate(bell)
	if err != nil {
		log.Fatal(err)
	}

	for index, probability := range state.Probabilities() {
		fmt.Printf("|%02b> %.2f\n", index, probability)
	}
}
```

```
|00> 0.50
|01> 0.00
|10> 0.00
|11> 0.50
```

The two qubits are always measured with the same value. A similar program is in [`examples/bell`](examples/bell):

```bash
go run ./examples/bell
```

## Gates

| Method | Gate |
|---|---|
| `H(q)` | Hadamard |
| `X(q)`, `Y(q)`, `Z(q)` | Pauli gates |
| `S(q)`, `T(q)` | Phase gates (π/2 and π/4) |
| `CNOT(control, target)`, `CZ(control, target)` | Controlled X and Z |
| `CCNOT(c1, c2, target)` | Toffoli |
| `Swap(a, b)` | SWAP, built from 3 CNOTs |

Calls can be chained. If one is invalid, the circuit keeps the first error, ignores the calls that
follow, and `Simulate` returns that error. `Append` adds the gates of another circuit.

Qubit 0 is the least significant bit, as in Qiskit: in `|10>`, qubit 1 is 1 and qubit 0 is 0.

## How it works

Describing a circuit is separate from running it: `circuit` knows nothing about simulation, and
`sim/statevector` runs circuits by storing all 2ⁿ complex amplitudes of the state.

A gate is never expanded into its full 2ⁿ × 2ⁿ matrix. It is applied in place, two amplitudes at a time:

| Qubits | State vector | Full matrix of one gate |
|---:|---:|---:|
| 10 | 16 KiB | 16 MiB |
| 20 | 16 MiB | 16 TiB |
| 30 (maximum) | 16 GiB | 16 EiB |

## Project facts

- **Dependencies:** none, only the standard library.
- **Coverage:** CI fails below 95%.
- **CI on `main` and pull requests:** linting, race detector, and tests on Linux, macOS and Windows.

<!-- TODO (M5): simulation time per number of qubits, from real benchmarks. -->

## Roadmap

- [x] State vector and single-qubit gates
- [ ] Controlled gates and circuit builder *(in progress)*
- [ ] Measurement and shots
- [ ] Algorithms: Deutsch–Jozsa, Grover, QFT, Shor
- [ ] Performance: parallel simulation and benchmarks
- [ ] Parametric gates and gradients
- [ ] Noise simulation
- [ ] OpenQASM 3 import/export and circuit drawing
- [ ] First release, v0.1.0

## Development

```bash
git config core.hooksPath .githooks   # run the CI checks before every push
go test ./...
```

The hook needs [golangci-lint](https://golangci-lint.run) v2.

## License

[MIT](LICENSE)
