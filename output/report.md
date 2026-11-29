# Material Slot / Instance / Draw-Record Mapping Report

- instances: 5 (healthy 1, misbound 4)
- mismatched draw records: 8
- orphan slots (assigned but never submitted): [4]
- unused slots (no assignment, no record): [5 6 7]

## Material slot checklist

| slot | name | color (hex) | assigned to instance | referenced by records | status |
| ---: | :--- | :--- | ---: | :--- | :--- |
| 0 | front-cover | #D7263D | 0 | r0, r1, r2, r3 | healthy |
| 1 | rear-cover | #F46036 | 1 | r4, r5 | misbound |
| 2 | battery-door | #2A9D8F | 2 | r6, r7 | misbound |
| 3 | side-bracket | #264653 | 3 | r8, r9 | misbound |
| 4 | top-rail | #E9C46A | 4 | - | orphan |
| 5 | spare-metal | #8338EC | - | - | unused |
| 6 | spare-rubber | #43AAED | - | - | unused |
| 7 | spare-decal | #90BE6D | - | - | unused |

## Draw-record mapping

| record | instance | expected slot | bound slot | result |
| ---: | ---: | ---: | ---: | :--- |
| r0 | 0 | 0 | 0 | ok |
| r1 | 0 | 0 | 0 | ok |
| r2 | 1 | 1 | 0 | MISMATCH |
| r3 | 1 | 1 | 0 | MISMATCH |
| r4 | 2 | 2 | 1 | MISMATCH |
| r5 | 2 | 2 | 1 | MISMATCH |
| r6 | 3 | 3 | 2 | MISMATCH |
| r7 | 3 | 3 | 2 | MISMATCH |
| r8 | 4 | 4 | 3 | MISMATCH |
| r9 | 4 | 4 | 3 | MISMATCH |

## Instance heat summary

| instance | part | expected slot | bound slots | health | mean distance | pixels changed |
| ---: | :--- | ---: | :--- | :--- | ---: | ---: |
| 0 | front-cover | 0 | [0 0] | healthy | 0.0000 | 0.0% |
| 1 | rear-cover | 1 | [0 0] | misbound | 0.0204 | 93.3% |
| 2 | battery-door | 2 | [1 1] | misbound | 0.2495 | 92.8% |
| 3 | side-bracket | 3 | [2 2] | misbound | 0.0532 | 92.8% |
| 4 | top-rail | 4 | [3 3] | misbound | 0.2592 | 92.9% |

## Slot-edit probe under correct mapping

edited slot `2` for target instance `2`; isolated = true

| instance | pixels | changed | changed % | mean delta | role |
| ---: | ---: | ---: | ---: | ---: | :--- |
| 0 | 13200 | 0 | 0.0% | 0.0000 | unchanged |
| 1 | 13200 | 0 | 0.0% | 0.0000 | unchanged |
| 2 | 13200 | 12546 | 95.0% | 0.3472 | target |
| 3 | 13200 | 0 | 0.0% | 0.0000 | unchanged |
| 4 | 13200 | 0 | 0.0% | 0.0000 | unchanged |

## Slot-edit probe under buggy submitted-slot mapping

edited slot `2` for target instance `2`; isolated = false
bleed reached instances: [3]
note: under the buggy mapping the slot paints another part, so the target only changes where its adaptive label color shifts.

| instance | pixels | changed | changed % | mean delta | role |
| ---: | ---: | ---: | ---: | ---: | :--- |
| 0 | 13200 | 0 | 0.0% | 0.0000 | unchanged |
| 1 | 13200 | 0 | 0.0% | 0.0000 | unchanged |
| 2 | 13200 | 297 | 2.2% | 0.0181 | target |
| 3 | 13200 | 12249 | 92.8% | 0.3291 | BLEED |
| 4 | 13200 | 0 | 0.0% | 0.0000 | unchanged |

## Rendered artifacts

- 01_correct_mapping.png: `output/01_correct_mapping.png`
- 02_buggy_mapping.png: `output/02_buggy_mapping.png`
- 03_difference_heatmap.png: `output/03_difference_heatmap.png`
- 04_edit_correct_mapping.png: `output/04_edit_correct_mapping.png`
- 05_edit_buggy_mapping.png: `output/05_edit_buggy_mapping.png`

