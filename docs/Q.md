# ZMath Q

Use the local circuit terminal to see what happens after each gate. Everything runs on the CPU. It needs no API key or hardware account.

~~~sh
zmath q shell
~~~

At the `q>` prompt, enter each line below. The terminal keeps your draft and replays it from the all-zero state after each successful line.

~~~text
h 0
cx 0 1
probs
v14
save bell.zq
~~~

The first line puts qubit zero into a superposition. The second flips qubit one only on the branch where qubit zero is one. The outcomes are 00 and 11 with probability one half each. The rightmost bit is qubit zero. The last two lines add V14 labels and save a new circuit. A failed line leaves your draft untouched. Type `show`, `code`, `undo`, `reset` or `exit`.

## Give an AI assistant a precise task

> Write a ZMath Q file named chain.zq. Prepare four qubits with a Hadamard on qubit zero and a chain of controlled flips. Show probabilities. Run zmath check chain.zq and zmath run chain.zq. Verify that only 0000 and 1111 occur. Explain the effect of undoing the last flip.

From a system terminal, try these commands on the examples. Use new names for build outputs.

~~~sh
zmath q bell
zmath q "zry 0 7; mirror 0 7; probs"
zmath q circuits/register.zq
zmath import circuits/bell.zq
zmath build circuits/bell.zq -o bell.zmb
zmath run bell.zmb
zmath native circuits/bell.zq -o bell-simulator
~~~

The compiler translates .zq to standard ZMath Code. The VM, portable bytecode and Go native backend use the same local simulation. A native executable needs no running ZMath service. Use `zmath import` to inspect or save the generated .zm source. In the regular ZMath terminal, `:q bell` runs one example without altering the current draft. The separate circuit terminal accepts one instruction per line or several separated by semicolons. The first # starts a comment.

## Operations

| Instruction | Effect |
|---|---|
| `qubits 3` | Optional first declaration. Otherwise infer the width from the gates. Use 1 to 14 qubits. |
| `h 0`, `x 0`, `z 0`, `s 0`, `t 0` | Apply a Hadamard, flip or phase gate. S and T use Z rotations equivalent up to global phase. |
| `rx 0 pi/2`, `ry 0 -0.75`, `rz 0 -pi/4` | Rotate a qubit. Angles are finite decimal radians, pi or pi divided by a positive integer. |
| `cx 0 1`, `cz 0 1`, `swap 0 1` | Controlled operations or exchange. Use two different indexes. |
| `bell`, `bell 1 2`, `ghz 5` | Append preparation gates. Start from a fresh register for the usual Bell or GHZ state. |
| `zry 0 7`, `mirror 0 7` | Rotate by the chosen V14 angle or its negative. The value runs from 0 to 31. |
| `zry 0 −0 0` | Select the V14 value by an ordered pair of phase names from [the table](../data/vocabulary.csv). Unused pairs are rejected. |
| `orient 0 −0`, `unorient 0 0` | Rotate +Z to a named direction, or apply the inverse rotation. The last token is a phase name. ASCII `-0` and `--0` also work. |
| `barrier` | Preserve a register-wide scheduling boundary on export. This leaves the local state unchanged. |
| `v14` | Include the six-symbol phase pair and 14-bit word for each displayed state in registers up to five qubits. |
| `shots 4096`, `seed 42` | Draw 1 to 1,000,000 simulated computational-basis samples. Defaults are 1,024 and 42. The allowed seed range is 0 through 2,147,483,647. |
| `probs` | Show calculated probabilities above 10⁻¹⁴ in place of sampling. |

The readout settings apply at the end of a circuit. Use each setting at most once. The console shows the first 64 occupied states in index order and reports the number of further states. Use `qsample(shots, seed)` inside a .zm function for the full histogram. Its deterministic simulation draws independent samples without modifying the register. There is no intermediate collapse, physical noise model or physical quantum execution. Keep the existing VM memory and execution limits in mind for large circuits.

## Compare two directions

The words in [the direction example](../circuits/directions.zq) use the same [signed axes](SYMBOLS.md#computing-with-the-directions) as `phasedot`. On a fresh qubit, `orient` prepares a signed Pauli eigenstate. The X directions use Ry(±π/2), the Y directions use Rx(∓π/2), and the Z directions use identity and X. The inverse operation `unorient` selects the comparison basis. Neither operation resets the state.

For preparation **a** and comparison **b**, the ideal expectation of the final Z measurement is **P(0) − P(1) = phasedot(a,b)**. A matching direction gives 0 on every ideal shot. Opposites give 1. Different axes give equal probabilities. This follows from projecting one unit Bloch vector onto the other. The example compares +X to +X, +Y and −X. It produces 100 and 110 with probability one half each. The rightmost digit belongs to qubit zero.

## Export a circuit

~~~sh
zmath check circuits/directions.zq
zmath run circuits/directions.zq
zmath emit-cqasm circuits/directions.zq -o directions.cq
~~~

Omit `-o` to print [cQASM 3.0](https://www.quantum-inspire.com/kbase/cqasm/) to standard output. Export shares the parser and operand checks with simulation, expands compound gates, expresses CX as H–CZ–H on the target and ends with `b = measure q`. The exporter only writes text. Set the number of shots at the provider. The local `seed`, `probs` and `v14` options have no hardware effect.

Check the target register width, connectivity, gate support and angle precision before submitting. The exporter does not route gates. For instance, [Tuna hardware](https://www.quantum-inspire.com/kbase/tuna-operational-specifics/) rounds rotations to multiples of π/36. The axis rotations above lie on that grid. The V14 angles below generally require rounding. The [provider terms](https://www.quantum-inspire.com/terms-and-conditions/) also apply.

## V14 mirror rule

For the 5-bit index k, this compiler defines

**θ(k) = π(2k − 31) / 32**

A bitwise five-bit complement gives 31 − k. Substituting into the formula yields θ(31 − k) = −θ(k). Consecutive Y rotations by these two angles cancel, including on a superposition. In the generated .zm program the mirror operator acts on a typed ZBA word. This angle convention is a design choice for reversible control. Ordinary inverse rotations explain the cancellation. Floating-point rounding still applies.

## Automation

The JSON bridge accepts this single-line request.

~~~json
{"action":"run","language":"zq","source":"h 0\ncx 0 1\nprobs"}
~~~

Change the action to `check` or `translate` for validation or generated source. The separate [four-lane simulation](../bench/automatic/README.md) runs automatically for dot and zdot. The digit classifier is a classical CPU example. No hardware data or hardware speed claims are involved.
