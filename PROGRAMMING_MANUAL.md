# HARVARD MARK I PROGRAMMING MANUAL

## TABLE OF CONTENTS

1. Introduction
2. Machine Architecture
3. Instruction Format
4. Complete Instruction Set
5. Programming Examples
6. Timing Considerations
7. Best Practices
8. Appendix: Historical Notes

---

## 1. INTRODUCTION

The Harvard Mark I (Automatic Sequence Controlled Calculator) was completed in 1944 at Harvard University. This manual provides complete documentation for programming the Mark I emulator, which faithfully reproduces the behavior of the original electromechanical machine.

### Key Characteristics

- Pure decimal arithmetic (not binary)
- 72 registers, each holding 23 decimal digits
- Sequential execution from punched paper tape
- No symbolic assembly language
- All instructions are numeric codes

---

## 2. MACHINE ARCHITECTURE

### 2.1 Memory Organization

The Mark I contains 72 storage registers, numbered 00 through 71. Each register can hold a signed decimal number of up to 23 digits.

Register Format:
```
+00000000000000000000000
│└─────────────┬─────────────┘
│              └─ 23 decimal digits
└─ Sign (+ or -)
```

### 2.2 The Accumulator

The accumulator is a special register used for arithmetic operations. Most arithmetic instructions operate on the accumulator and a memory location.

### 2.3 Program Counter

The program counter (PC) tracks the current position in the instruction tape. It advances sequentially unless modified by jump instructions.

### 2.4 Input/Output

- Input: Punched paper tape (instructions and data)
- Output: Electric typewriter or card punch

---

## 3. INSTRUCTION FORMAT

Each instruction consists of exactly 10 decimal digits, arranged as follows:

```
XXXX YYYY ZZ
│    │    └─ Operation Code (2 digits)
│    └────── Address 2 or Constant (4 digits)
└─────────── Address 1 (4 digits)
```

### Field Descriptions

**XXXX (Address 1)**
- Primary address field
- Typically specifies source or destination register
- Valid range: 0000-9999 (mapped to registers 00-71 via modulo)

**YYYY (Address 2)**
- Secondary address or constant value
- Usage depends on operation code
- Valid range: 0000-9999

**ZZ (Operation Code)**
- Specifies the operation to perform
- Valid range: 00-99
- See Section 4 for complete list

### Example Instructions

```
0000 0100 21    Load constant 100 into register 0
0002 0001 01    Add register 1 to accumulator
0005 0000 22    Store accumulator in register 5
0000 0000 99    Halt execution
```

---

## 4. COMPLETE INSTRUCTION SET

### 4.1 Arithmetic Operations (Basic)

#### OpCode 01: ADD
**Format:** 0000 YYYY 01
**Description:** Adds the value at address YYYY to the accumulator
**Timing:** ~0.3 seconds
**Example:**
```
0000 0005 01    Add register 5 to accumulator
```

#### OpCode 02: SUB
**Format:** 0000 YYYY 02
**Description:** Subtracts the value at address YYYY from the accumulator
**Timing:** ~0.3 seconds
**Example:**
```
0000 0003 02    Subtract register 3 from accumulator
```

#### OpCode 03: MUL
**Format:** 0000 YYYY 03
**Description:** Multiplies the accumulator by the value at address YYYY
**Timing:** ~6 seconds
**Example:**
```
0000 0002 03    Multiply accumulator by register 2
```

#### OpCode 04: DIV
**Format:** 0000 YYYY 04
**Description:** Divides the accumulator by the value at address YYYY
**Timing:** ~15.3 seconds
**Example:**
```
0000 0004 04    Divide accumulator by register 4
```

### 4.2 Arithmetic Operations (Advanced)

#### OpCode 05: ABS
**Format:** 0000 0000 05
**Description:** Replaces accumulator with its absolute value
**Example:**
```
0000 0000 05    Accumulator = |accumulator|
```

#### OpCode 06: NEG
**Format:** 0000 0000 06
**Description:** Negates the accumulator (changes sign)
**Example:**
```
0000 0000 06    Accumulator = -accumulator
```

#### OpCode 07: SQR
**Format:** 0000 0000 07
**Description:** Squares the accumulator
**Example:**
```
0000 0000 07    Accumulator = accumulator^2
```

#### OpCode 08: SQRT
**Format:** 0000 0000 08
**Description:** Calculates square root of accumulator
**Example:**
```
0000 0000 08    Accumulator = sqrt(accumulator)
```

#### OpCode 09: RECIP
**Format:** 0000 0000 09
**Description:** Calculates reciprocal (1/x) of accumulator
**Example:**
```
0000 0000 09    Accumulator = 1/accumulator
```

### 4.3 Transcendental Functions

**WARNING:** These operations are extremely slow on the real Mark I (~60 seconds each)

#### OpCode 10: LOG
**Format:** 0000 0000 10
**Description:** Natural logarithm of accumulator
**Timing:** ~60 seconds

#### OpCode 11: LOG10
**Format:** 0000 0000 11
**Description:** Base-10 logarithm of accumulator
**Timing:** ~60 seconds

#### OpCode 12: EXP
**Format:** 0000 0000 12
**Description:** Exponential (e^x) of accumulator
**Timing:** ~60 seconds

#### OpCode 13: POW
**Format:** 0000 YYYY 13
**Description:** Raises accumulator to power of value at YYYY
**Timing:** Variable

### 4.4 Trigonometric Functions

**WARNING:** These operations are extremely slow on the real Mark I (~60 seconds each)
**NOTE:** All angles are in radians

#### OpCode 14: SIN
**Format:** 0000 0000 14
**Description:** Sine of accumulator
**Timing:** ~60 seconds

#### OpCode 15: COS
**Format:** 0000 0000 15
**Description:** Cosine of accumulator
**Timing:** ~60 seconds

#### OpCode 16: TAN
**Format:** 0000 0000 16
**Description:** Tangent of accumulator
**Timing:** ~60 seconds

#### OpCode 17: ASIN
**Format:** 0000 0000 17
**Description:** Arc sine of accumulator

#### OpCode 18: ACOS
**Format:** 0000 0000 18
**Description:** Arc cosine of accumulator

#### OpCode 19: ATAN
**Format:** 0000 0000 19
**Description:** Arc tangent of accumulator

### 4.5 Data Transfer Operations

#### OpCode 20: TRANSFER
**Format:** XXXX YYYY 20
**Description:** Transfers value from register XXXX to register YYYY
**Example:**
```
0005 0010 20    Copy register 5 to register 10
```

#### OpCode 21: LOAD
**Format:** XXXX YYYY 21
**Description:** Loads constant YYYY into register XXXX
**Example:**
```
0003 0042 21    Load constant 42 into register 3
```

#### OpCode 22: STORE
**Format:** XXXX 0000 22
**Description:** Stores accumulator value into register XXXX
**Example:**
```
0007 0000 22    Store accumulator in register 7
```

#### OpCode 23: COPY
**Format:** XXXX YYYY 23
**Description:** Copies value from XXXX to YYYY
**Example:**
```
0001 0002 23    Copy register 1 to register 2
```

#### OpCode 24: SWAP
**Format:** XXXX YYYY 24
**Description:** Swaps values of registers XXXX and YYYY
**Example:**
```
0003 0004 24    Swap registers 3 and 4
```

#### OpCode 25: CLEAR
**Format:** XXXX 0000 25
**Description:** Clears (zeros) register XXXX
**Example:**
```
0005 0000 25    Clear register 5
```

### 4.6 Control Flow Operations

#### OpCode 30: JUMP
**Format:** XXXX 0000 30
**Description:** Unconditional jump to instruction XXXX
**Example:**
```
0010 0000 30    Jump to instruction 10
```

#### OpCode 31: JUMPZ
**Format:** XXXX 0000 31
**Description:** Jump to XXXX if accumulator is zero
**Example:**
```
0020 0000 31    Jump to instruction 20 if accumulator = 0
```

#### OpCode 32: JUMPN
**Format:** XXXX 0000 32
**Description:** Jump to XXXX if accumulator is negative
**Example:**
```
0015 0000 32    Jump to instruction 15 if accumulator < 0
```

#### OpCode 33: JUMPP
**Format:** XXXX 0000 33
**Description:** Jump to XXXX if accumulator is positive
**Example:**
```
0025 0000 33    Jump to instruction 25 if accumulator > 0
```

#### OpCode 34: JUMPNZ
**Format:** XXXX 0000 34
**Description:** Jump to XXXX if accumulator is not zero
**Example:**
```
0030 0000 34    Jump to instruction 30 if accumulator != 0
```

#### OpCode 35: CALL
**Format:** XXXX 0000 35
**Description:** Call subroutine at XXXX (simulated)
**Example:**
```
0100 0000 35    Call subroutine at instruction 100
```

#### OpCode 36: RETURN
**Format:** 0000 0000 36
**Description:** Return from subroutine (simulated)
**Example:**
```
0000 0000 36    Return from subroutine
```

### 4.7 Input/Output Operations

#### OpCode 40: READ
**Format:** XXXX 0000 40
**Description:** Reads next value from data tape into register XXXX
**Example:**
```
0001 0000 40    Read next data value into register 1
```

#### OpCode 41: WRITE
**Format:** XXXX 0000 41
**Description:** Writes value of register XXXX to output
**Example:**
```
0005 0000 41    Write register 5 to output
```

#### OpCode 42: READCARD
**Format:** XXXX 0000 42
**Description:** Reads from punched card into register XXXX (simulated)

#### OpCode 43: PUNCH
**Format:** XXXX 0000 43
**Description:** Punches value of register XXXX to card (simulated)

#### OpCode 44: PRINT
**Format:** XXXX 0000 44
**Description:** Prints value of register XXXX with formatting

### 4.8 Comparison Operations

#### OpCode 50: COMPARE
**Format:** 0000 YYYY 50
**Description:** Compares accumulator with value at YYYY

#### OpCode 51: MAX
**Format:** 0000 YYYY 51
**Description:** Stores maximum of accumulator and YYYY in accumulator

#### OpCode 52: MIN
**Format:** 0000 YYYY 52
**Description:** Stores minimum of accumulator and YYYY in accumulator

### 4.9 Machine Control Operations

#### OpCode 98: STOP
**Format:** 0000 0000 98
**Description:** Stops and waits for operator intervention

#### OpCode 99: HALT
**Format:** 0000 0000 99
**Description:** Halts program execution
**Example:**
```
0000 0000 99    Halt the machine
```

#### OpCode 00: NOP
**Format:** 0000 0000 00
**Description:** No operation (wastes mechanical time)
**Example:**
```
0000 0000 00    Do nothing
```

---

## 5. PROGRAMMING EXAMPLES

### 5.1 Simple Addition

Calculate 100 + 250 and output the result:

```
# Load 100 into register 0
0000 0100 21

# Load 250 into register 1
0001 0250 21

# Add register 1 to accumulator
0000 0001 01

# Add register 0 to accumulator
0000 0000 01

# Store result in register 2
0002 0000 22

# Write result
0002 0000 41

# Halt
0000 0000 99
```

### 5.2 Multiplication

Calculate 12 × 5:

```
# Load 12 into register 0
0000 0012 21

# Load 5 into register 1
0001 0005 21

# Load register 0 into accumulator
0000 0000 01

# Multiply by register 1
0000 0001 03

# Store result
0002 0000 22

# Write result (should be 60)
0002 0000 41

# Halt
0000 0000 99
```

### 5.3 Conditional Branch

Test if a number is negative:

```
# Load -5 into register 0
0000 0005 21
0000 0000 06

# Store in register 0
0000 0000 22

# Load register 0 to accumulator
0000 0000 01

# Jump to instruction 8 if negative
0008 0000 32

# This is skipped (positive path)
0001 0999 21
0007 0000 30

# Negative path starts here (instruction 8)
0001 0111 21

# Write result
0001 0000 41

# Halt
0000 0000 99
```

### 5.4 Loop Example

Sum numbers from 1 to 10:

```
# Initialize sum (register 0) to 0
0000 0000 21

# Initialize counter (register 1) to 1
0001 0001 21

# Initialize limit (register 2) to 10
0002 0010 21

# LOOP START (instruction 3)
# Add counter to accumulator
0000 0001 01

# Store back to sum
0000 0000 22

# Increment counter
0001 0001 01
0001 0001 21

# Load counter to accumulator
0000 0001 01

# Compare with limit (subtract)
0000 0002 02

# Jump to loop if not done (simplified)
0003 0000 32

# Write sum
0000 0000 41

# Halt
0000 0000 99
```

### 5.5 Reading Data from Tape

Read two numbers and add them:

```
# Read first number into register 0
0000 0000 40

# Read second number into register 1
0001 0000 40

# Add register 0 to accumulator
0000 0000 01

# Add register 1 to accumulator
0000 0001 01

# Store result
0002 0000 22

# Write result
0002 0000 41

# Halt
0000 0000 99

# Data section
DATA:
123
456
```

---

## 6. TIMING CONSIDERATIONS

### 6.1 Operation Timing (Historical)

The Mark I was extremely slow by modern standards. Here are typical execution times:

| Operation | Time |
|-----------|------|
| Addition/Subtraction | 0.3 seconds |
| Multiplication | 6 seconds |
| Division | 15.3 seconds |
| Logarithm | 60+ seconds |
| Trigonometric | 60+ seconds |

### 6.2 Programming Implications

1. **Minimize Expensive Operations:** Avoid division and transcendental functions when possible
2. **Precompute Constants:** Calculate constant values beforehand
3. **Use Tables:** For trigonometric values, use lookup tables
4. **Optimize Loops:** Minimize operations inside loops

### 6.3 Emulator Speed Control

The emulator allows you to adjust mechanical delay:

```
speed 100    Set delay to 100ms per instruction
speed 500    Set delay to 500ms (default)
speed 0      Run at maximum speed (no delay)
```

---

## 7. BEST PRACTICES

### 7.1 Code Organization

1. **Comment Your Code:** Use # for comments
2. **Use Consistent Spacing:** Format instructions as XXXX YYYY ZZ
3. **Document Registers:** Note which registers store what values
4. **Label Sections:** Use comments to mark code sections

Example:
```
# PROGRAM: Calculate factorial
# Register 0: Input value
# Register 1: Result
# Register 2: Counter

# Initialize
0000 0005 21    Load 5 into register 0
0001 0001 21    Initialize result to 1
```

### 7.2 Register Management

1. **Reserve Registers:** Dedicate specific registers for specific purposes
2. **Document Usage:** Always comment register purposes
3. **Avoid Conflicts:** Don't reuse registers carelessly

### 7.3 Error Prevention

1. **Check Division:** Ensure divisor is never zero
2. **Range Checking:** Verify values fit in 23 digits
3. **Test Branches:** Verify all conditional paths
4. **Validate Data:** Check input data from tape

### 7.4 Debugging Techniques

1. **Use WRITE:** Output intermediate values
2. **Step Through:** Use step mode in emulator
3. **Check Registers:** Dump memory frequently
4. **Pedagogical Mode:** Enable explanations

---

## 8. APPENDIX: HISTORICAL NOTES

### 8.1 The Real Mark I

The Harvard Mark I was:
- Completed in 1944
- 51 feet long, 8 feet high
- Weighed 10,000 pounds
- Used 760,000 components
- Had 500 miles of wire
- Operated 24 hours a day during WWII

### 8.2 Programming the Original

Programming the Mark I involved:
- Punching paper tape by hand
- No symbolic assembly language
- All numeric codes
- Physical tape splicing for loops
- Manual calculation of addresses

### 8.3 Notable Programs

The Mark I was used for:
- Ballistics calculations
- Manhattan Project computations
- Naval gunnery tables
- Mathematical research

### 8.4 Grace Hopper

Grace Hopper was one of the first programmers of the Mark I. She:
- Wrote the operator's manual (1946)
- Coined the term "debugging" (moth in relay)
- Later developed the first compiler
- Became a Rear Admiral in the US Navy

### 8.5 Legacy

The Mark I demonstrated:
- Feasibility of automatic computation
- Importance of stored programs (later)
- Need for better programming methods
- Foundation for modern computing

---

## QUICK REFERENCE CARD

### Common Operations

```
Load constant:     XXXX YYYY 21
Add:               0000 YYYY 01
Subtract:          0000 YYYY 02
Multiply:          0000 YYYY 03
Divide:            0000 YYYY 04
Store:             XXXX 0000 22
Write output:      XXXX 0000 41
Jump:              XXXX 0000 30
Jump if zero:      XXXX 0000 31
Jump if negative:  XXXX 0000 32
Jump if positive:  XXXX 0000 33
Read data:         XXXX 0000 40
Halt:              0000 0000 99
```

### Register Conventions

```
Register 00-09:  General purpose
Register 10-19:  Loop counters
Register 20-29:  Temporary values
Register 30-39:  Input data
Register 40-49:  Output data
Register 50-71:  Reserved/Special
```

---

END OF MANUAL
