# Utilities

Everyday converters and calculators.

81 tools in the catalog. 6 implemented.

Implemented tools are listed first.

## Contents

- [`bytes-converter`](#bytes-converter) (implemented)
- [`noise-generator`](#noise-generator) (implemented)
- [`percentage-calculator`](#percentage-calculator) (implemented)
- [`roman-numerals`](#roman-numerals) (implemented)
- [`temperature-converter`](#temperature-converter) (implemented)
- [`tone-generator`](#tone-generator) (implemented)
- [`add-days`](#add-days) (stub)
- [`age-calculator`](#age-calculator) (stub)
- [`amount-in-words`](#amount-in-words) (stub)
- [`area-converter`](#area-converter) (stub)
- [`average-calculator`](#average-calculator) (stub)
- [`barcode-generator`](#barcode-generator) (stub)
- [`bmi-calculator`](#bmi-calculator) (stub)
- [`cagr-calculator`](#cagr-calculator) (stub)
- [`calorie-calculator`](#calorie-calculator) (stub)
- [`compound-interest`](#compound-interest) (stub)
- [`countdown-timer`](#countdown-timer) (stub)
- [`date-difference`](#date-difference) (stub)
- [`dice-roller`](#dice-roller) (stub)
- [`discount-calculator`](#discount-calculator) (stub)
- [`duration-calculator`](#duration-calculator) (stub)
- [`ean-barcode`](#ean-barcode) (stub)
- [`electricity-cost-calculator`](#electricity-cost-calculator) (stub)
- [`emi-calculator`](#emi-calculator) (stub)
- [`exponent-calculator`](#exponent-calculator) (stub)
- [`factorial-calculator`](#factorial-calculator) (stub)
- [`fraction-calculator`](#fraction-calculator) (stub)
- [`freelance-rate-calculator`](#freelance-rate-calculator) (stub)
- [`fuel-cost-calculator`](#fuel-cost-calculator) (stub)
- [`gcd-lcm`](#gcd-lcm) (stub)
- [`inflation-calculator`](#inflation-calculator) (stub)
- [`iso-8601-formatter`](#iso-8601-formatter) (stub)
- [`length-converter`](#length-converter) (stub)
- [`loan-calculator`](#loan-calculator) (stub)
- [`logarithm-calculator`](#logarithm-calculator) (stub)
- [`metronome`](#metronome) (stub)
- [`modulo-calculator`](#modulo-calculator) (stub)
- [`mortgage-calculator`](#mortgage-calculator) (stub)
- [`number-to-words`](#number-to-words) (stub)
- [`pace-calculator`](#pace-calculator) (stub)
- [`percentage-change`](#percentage-change) (stub)
- [`pomodoro-timer`](#pomodoro-timer) (stub)
- [`prime-checker`](#prime-checker) (stub)
- [`proportion-calculator`](#proportion-calculator) (stub)
- [`qr-generator`](#qr-generator) (stub)
- [`qr-scanner`](#qr-scanner) (stub)
- [`quadratic-solver`](#quadratic-solver) (stub)
- [`random-color`](#random-color) (stub)
- [`random-name`](#random-name) (stub)
- [`random-number`](#random-number) (stub)
- [`random-picker`](#random-picker) (stub)
- [`ratio-calculator`](#ratio-calculator) (stub)
- [`relative-time`](#relative-time) (stub)
- [`resolution-calculator`](#resolution-calculator) (stub)
- [`roi-calculator`](#roi-calculator) (stub)
- [`rule-of-72`](#rule-of-72) (stub)
- [`salary-calculator`](#salary-calculator) (stub)
- [`savings-goal`](#savings-goal) (stub)
- [`scientific-calculator`](#scientific-calculator) (stub)
- [`scientific-calculator-pro`](#scientific-calculator-pro) (stub)
- [`simple-interest`](#simple-interest) (stub)
- [`sip-calculator`](#sip-calculator) (stub)
- [`speed-converter`](#speed-converter) (stub)
- [`split-bill`](#split-bill) (stub)
- [`stopwatch`](#stopwatch) (stub)
- [`time-calculator`](#time-calculator) (stub)
- [`timer`](#timer) (stub)
- [`timezone-converter`](#timezone-converter) (stub)
- [`tip-calculator`](#tip-calculator) (stub)
- [`unit-converter`](#unit-converter) (stub)
- [`unit-price`](#unit-price) (stub)
- [`upc-barcode`](#upc-barcode) (stub)
- [`vat-calculator`](#vat-calculator) (stub)
- [`vcard-qr`](#vcard-qr) (stub)
- [`volume-converter`](#volume-converter) (stub)
- [`week-number`](#week-number) (stub)
- [`weight-converter`](#weight-converter) (stub)
- [`weighted-average`](#weighted-average) (stub)
- [`wifi-qr`](#wifi-qr) (stub)
- [`working-days`](#working-days) (stub)
- [`world-clock`](#world-clock) (stub)

## `bytes-converter`

**Bytes Converter** (implemented)

Convert bytes units instantly.

```bash
vu run bytes-converter "1024"
```

## `noise-generator`

**White / Pink / Brown Noise** (implemented)

Noise for focus, sleep or acoustic testing.

```bash
vu run noise-generator --seconds 0.5 --rate 44100 --out noise.wav
```

## `percentage-calculator`

**Percentage Calculator** (implemented)

Percent of, what percent, change and difference.

```bash
vu run percentage-calculator --mode of --a 25 --b 200
```

## `roman-numerals`

**Roman Numeral Converter** (implemented)

Numbers to Roman numerals and back (1–3999).

```bash
vu run roman-numerals --to roman 42
```

## `temperature-converter`

**Temperature Converter** (implemented)

Convert temperature units instantly.

```bash
vu run temperature-converter --from C --to F 0
```

## `tone-generator`

**Tone Generator** (implemented)

Sine, square, saw and triangle tones at any frequency.

```bash
vu run tone-generator --freq 440 --seconds 0.5 --rate 44100 --out tone.wav
```

## `add-days`

**Add / Subtract Days** (stub)

The date N days before or after another.

```bash
vu --json run add-days
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `age-calculator`

**Age Calculator** (stub)

Exact age in years, months and days, and the next birthday.

```bash
vu --json run age-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `amount-in-words`

**Amount in Words (Cheque Writer)** (stub)

Money amounts written out for cheques and invoices.

```bash
vu --json run amount-in-words
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `area-converter`

**Area Converter** (stub)

Convert area units instantly.

```bash
vu --json run area-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `average-calculator`

**Average Calculator** (stub)

Mean, sum and count of a list of numbers.

```bash
vu --json run average-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `barcode-generator`

**Barcode Generator** (stub)

Code 128, EAN-13, UPC-A, EAN-8 and Code 39.

```bash
vu --json run barcode-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `bmi-calculator`

**BMI Calculator** (stub)

Body mass index and the healthy weight range for your height.

```bash
vu --json run bmi-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `cagr-calculator`

**CAGR Calculator** (stub)

Compound annual growth rate between two values.

```bash
vu --json run cagr-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `calorie-calculator`

**Calorie Calculator (TDEE)** (stub)

Daily calories to maintain, lose or gain weight.

```bash
vu --json run calorie-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `compound-interest`

**Compound Interest** (stub)

Growth with contributions, year by year.

```bash
vu --json run compound-interest
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `countdown-timer`

**Countdown** (stub)

Live countdown to (or time since) any date.

```bash
vu --json run countdown-timer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `date-difference`

**Date Difference** (stub)

Days, weeks and business days between dates.

```bash
vu --json run date-difference
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `dice-roller`

**Dice Roller & Coin Flip** (stub)

Roll any dice (d4–d100) or flip a coin.

```bash
vu --json run dice-roller
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `discount-calculator`

**Discount Calculator** (stub)

Sale price, savings and stacked discounts.

```bash
vu --json run discount-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `duration-calculator`

**Duration Calculator** (stub)

Add durations like 1h 30m + 2:20:00, convert to ISO 8601.

```bash
vu --json run duration-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `ean-barcode`

**EAN-13 Barcode** (stub)

Retail product barcodes with automatic check digit.

```bash
vu --json run ean-barcode
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `electricity-cost-calculator`

**Electricity Cost Calculator** (stub)

Running cost of a device per day, month and year.

```bash
vu --json run electricity-cost-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `emi-calculator`

**EMI Calculator** (stub)

Equated monthly installment for any loan.

```bash
vu --json run emi-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `exponent-calculator`

**Exponent & Root Calculator** (stub)

Powers and nth roots.

```bash
vu --json run exponent-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `factorial-calculator`

**Factorial Calculator** (stub)

Exact n! for large numbers.

```bash
vu --json run factorial-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `fraction-calculator`

**Fraction Calculator** (stub)

Add, subtract, multiply and divide fractions.

```bash
vu --json run fraction-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `freelance-rate-calculator`

**Freelance Rate Calculator** (stub)

Hourly and day rate from your income goal, costs and tax.

```bash
vu --json run freelance-rate-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `fuel-cost-calculator`

**Fuel Cost Calculator** (stub)

Trip fuel cost from distance, economy and price.

```bash
vu --json run fuel-cost-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `gcd-lcm`

**GCD & LCM Calculator** (stub)

Greatest common divisor and least common multiple.

```bash
vu --json run gcd-lcm
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `inflation-calculator`

**Inflation Calculator** (stub)

Future cost and purchasing power over time.

```bash
vu --json run inflation-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `iso-8601-formatter`

**ISO 8601 Formatter** (stub)

A date in ISO 8601, RFC 2822, Unix and more.

```bash
vu --json run iso-8601-formatter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `length-converter`

**Length Converter** (stub)

Convert length units instantly.

```bash
vu --json run length-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `loan-calculator`

**Loan Calculator** (stub)

Monthly payment, total interest and amortization.

```bash
vu --json run loan-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `logarithm-calculator`

**Logarithm Calculator** (stub)

log in any base, ln and log₂.

```bash
vu --json run logarithm-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `metronome`

**Metronome** (stub)

Accurate clicks with accents, 30–260 BPM.

```bash
vu --json run metronome
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `modulo-calculator`

**Modulo Calculator** (stub)

Modulo vs. remainder, and the integer quotient.

```bash
vu --json run modulo-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `mortgage-calculator`

**Mortgage Calculator** (stub)

Monthly payment, total interest and amortization.

```bash
vu --json run mortgage-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `number-to-words`

**Number to Words** (stub)

Write any number out in English words.

```bash
vu --json run number-to-words
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pace-calculator`

**Running Pace Calculator** (stub)

Pace, speed and race-time predictions.

```bash
vu --json run pace-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `percentage-change`

**Percentage Change** (stub)

Increase or decrease between two values.

```bash
vu --json run percentage-change
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pomodoro-timer`

**Pomodoro Timer** (stub)

Focus and break rounds (25/5/15) with sound.

```bash
vu --json run pomodoro-timer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `prime-checker`

**Prime Number Checker** (stub)

Is it prime? Prime factorization and the next prime.

```bash
vu --json run prime-checker
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `proportion-calculator`

**Proportion Calculator** (stub)

Solve a : b = c : x and simplify ratios.

```bash
vu --json run proportion-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `qr-generator`

**QR Code Generator** (stub)

Links, text, Wi-Fi, contacts and more, PNG or SVG.

```bash
vu --json run qr-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `qr-scanner`

**QR Code Scanner** (stub)

Read QR codes from images, screenshots or your camera.

```bash
vu --json run qr-scanner
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `quadratic-solver`

**Quadratic Equation Solver** (stub)

Real and complex roots of ax² + bx + c.

```bash
vu --json run quadratic-solver
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `random-color`

**Random Color Generator** (stub)

Random colors with HEX, RGB and HSL.

```bash
vu --json run random-color
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `random-name`

**Random Name Generator** (stub)

Made-up names and usernames for testing.

```bash
vu --json run random-name
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `random-number`

**Random Number Generator** (stub)

Secure random numbers in any range, unique or sorted.

```bash
vu --json run random-number
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `random-picker`

**Random Picker** (stub)

Pick winners or shuffle a list fairly.

```bash
vu --json run random-picker
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `ratio-calculator`

**Ratio Calculator** (stub)

Simplify ratios and solve a : b = c : x.

```bash
vu --json run ratio-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `relative-time`

**Relative Time** (stub)

“3 days ago” or “in 2 hours” for any date.

```bash
vu --json run relative-time
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `resolution-calculator`

**Resolution Calculator** (stub)

Megapixels, aspect ratio and pixel density.

```bash
vu --json run resolution-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `roi-calculator`

**ROI Calculator** (stub)

Return on investment, with annualized return.

```bash
vu --json run roi-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `rule-of-72`

**Rule of 72** (stub)

Years for an investment to double.

```bash
vu --json run rule-of-72
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `salary-calculator`

**Hourly ↔ Annual Salary** (stub)

Convert between hourly, weekly, monthly and yearly pay.

```bash
vu --json run salary-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `savings-goal`

**Savings Goal Calculator** (stub)

How long until you reach a savings target.

```bash
vu --json run savings-goal
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `scientific-calculator`

**Scientific Calculator** (stub)

Trigonometry, logs, powers, factorials and history.

```bash
vu --json run scientific-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `scientific-calculator-pro`

**Scientific Calculator Pro** (stub)

Full scientific calculator: trig, logs, powers, roots, factorials, nCr, memory and history.

```bash
vu --json run scientific-calculator-pro
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `simple-interest`

**Simple Interest** (stub)

Interest on a principal without compounding.

```bash
vu --json run simple-interest
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sip-calculator`

**SIP Calculator** (stub)

Future value of a monthly investment plan.

```bash
vu --json run sip-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `speed-converter`

**Speed Converter** (stub)

Convert speed units instantly.

```bash
vu --json run speed-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `split-bill`

**Split Bill Calculator** (stub)

Split a bill and tip between people.

```bash
vu --json run split-bill
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `stopwatch`

**Stopwatch** (stub)

Precise stopwatch with lap times.

```bash
vu --json run stopwatch
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `time-calculator`

**Time Calculator** (stub)

Add and subtract hours, minutes and seconds.

```bash
vu --json run time-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `timer`

**Countdown Timer** (stub)

Minutes-and-seconds timer with an alarm.

```bash
vu --json run timer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `timezone-converter`

**Time Zone Converter** (stub)

Compare a moment across time zones.

```bash
vu --json run timezone-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `tip-calculator`

**Tip Calculator** (stub)

Tip and split the bill.

```bash
vu --json run tip-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `unit-converter`

**Unit Converter** (stub)

Length, mass, temperature, data, speed and more.

```bash
vu --json run unit-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `unit-price`

**Unit Price Comparison** (stub)

Which pack is better value per gram, ml or piece.

```bash
vu --json run unit-price
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `upc-barcode`

**UPC-A Barcode** (stub)

US/Canada retail barcodes.

```bash
vu --json run upc-barcode
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `vat-calculator`

**VAT / GST / Sales Tax** (stub)

Add or remove tax from a price.

```bash
vu --json run vat-calculator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `vcard-qr`

**Contact QR Code (vCard)** (stub)

A scannable business card.

```bash
vu --json run vcard-qr
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `volume-converter`

**Volume Converter** (stub)

Convert volume units instantly.

```bash
vu --json run volume-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `week-number`

**Week Number** (stub)

ISO week number, day of year and week date ranges.

```bash
vu --json run week-number
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `weight-converter`

**Weight Converter** (stub)

Convert weight units instantly.

```bash
vu --json run weight-converter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `weighted-average`

**Weighted Average** (stub)

Average where each value has a weight.

```bash
vu --json run weighted-average
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `wifi-qr`

**Wi-Fi QR Code** (stub)

Let guests join your Wi-Fi by scanning.

```bash
vu --json run wifi-qr
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `working-days`

**Working Days Calculator** (stub)

Business days between dates, skipping weekends and holidays.

```bash
vu --json run working-days
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `world-clock`

**World Clock** (stub)

Current time across cities and time zones.

```bash
vu --json run world-clock
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
