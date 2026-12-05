package utilities

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func parseFloatFlag(in registry.Input, key string, argsFallback int) (float64, error) {
	if v := toolutil.Flag(in, key, ""); v != "" {
		return strconv.ParseFloat(v, 64)
	}
	if argsFallback >= 0 && argsFallback < len(in.Args) {
		return strconv.ParseFloat(in.Args[argsFallback], 64)
	}
	return 0, fmt.Errorf("missing %s", key)
}

func numOut(label string, result float64, meta map[string]any) (registry.Output, error) {
	if meta == nil {
		meta = map[string]any{}
	}
	meta["result"] = result
	return registry.Output{Stdout: label + "\n", ContentType: "text/plain", Meta: meta}, nil
}

func averageCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	nums, err := readFloats(in)
	if err != nil {
		return registry.Output{}, err
	}
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	avg := sum / float64(len(nums))
	return numOut(fmt.Sprintf("average=%g", avg), avg, map[string]any{"count": len(nums)})
}

func weightedAverage(ctx context.Context, in registry.Input) (registry.Output, error) {
	vals, err := readFloatList(toolutil.Flag(in, "values", ""))
	if err != nil {
		return registry.Output{}, err
	}
	weights, err := readFloatList(toolutil.Flag(in, "weights", ""))
	if err != nil {
		return registry.Output{}, err
	}
	if len(vals) == 0 || len(vals) != len(weights) {
		return registry.Output{}, fmt.Errorf("values/weights length mismatch")
	}
	var sum, wsum float64
	for i := range vals {
		sum += vals[i] * weights[i]
		wsum += weights[i]
	}
	if wsum == 0 {
		return registry.Output{}, fmt.Errorf("zero weight sum")
	}
	avg := sum / wsum
	return numOut(fmt.Sprintf("weighted_average=%g", avg), avg, nil)
}

func percentageChange(ctx context.Context, in registry.Input) (registry.Output, error) {
	a, err := parseFloatFlag(in, "from", 0)
	if err != nil {
		return registry.Output{}, err
	}
	b, err := parseFloatFlag(in, "to", 1)
	if err != nil {
		return registry.Output{}, err
	}
	if a == 0 {
		return registry.Output{}, fmt.Errorf("division by zero")
	}
	r := (b - a) / a * 100
	return numOut(fmt.Sprintf("change=%g%%", r), r, map[string]any{"from": a, "to": b})
}

func tipCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	bill, err := parseFloatFlag(in, "bill", 0)
	if err != nil {
		return registry.Output{}, err
	}
	pct, _ := parseFloatFlag(in, "percent", -1)
	if toolutil.Flag(in, "percent", "") == "" {
		pct = 15
	}
	tip := bill * pct / 100
	total := bill + tip
	return registry.Output{
		Stdout:      fmt.Sprintf("tip=%g\ntotal=%g\n", tip, total),
		ContentType: "text/plain",
		Meta:        map[string]any{"tip": tip, "total": total, "bill": bill, "percent": pct},
	}, nil
}

func discountCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	price, err := parseFloatFlag(in, "price", 0)
	if err != nil {
		return registry.Output{}, err
	}
	pct, err := parseFloatFlag(in, "percent", 1)
	if err != nil {
		return registry.Output{}, err
	}
	off := price * pct / 100
	final := price - off
	return registry.Output{Stdout: fmt.Sprintf("discount=%g\nfinal=%g\n", off, final), ContentType: "text/plain", Meta: map[string]any{"discount": off, "final": final}}, nil
}

func vatCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	amount, err := parseFloatFlag(in, "amount", 0)
	if err != nil {
		return registry.Output{}, err
	}
	rate, err := parseFloatFlag(in, "rate", 1)
	if err != nil {
		return registry.Output{}, err
	}
	mode := toolutil.Flag(in, "mode", "add")
	var vat, total float64
	if mode == "extract" {
		total = amount
		vat = amount - amount/(1+rate/100)
	} else {
		vat = amount * rate / 100
		total = amount + vat
	}
	return registry.Output{Stdout: fmt.Sprintf("vat=%g\ntotal=%g\n", vat, total), ContentType: "text/plain", Meta: map[string]any{"vat": vat, "total": total}}, nil
}

func splitBill(ctx context.Context, in registry.Input) (registry.Output, error) {
	total, err := parseFloatFlag(in, "total", 0)
	if err != nil {
		return registry.Output{}, err
	}
	people, err := parseFloatFlag(in, "people", 1)
	if err != nil || people < 1 {
		return registry.Output{}, fmt.Errorf("invalid --people")
	}
	each := total / people
	return numOut(fmt.Sprintf("each=%g", each), each, map[string]any{"people": people, "total": total})
}

func simpleInterest(ctx context.Context, in registry.Input) (registry.Output, error) {
	p, _ := parseFloatFlag(in, "principal", 0)
	r, _ := parseFloatFlag(in, "rate", 1)
	t, _ := parseFloatFlag(in, "years", 2)
	interest := p * r / 100 * t
	return numOut(fmt.Sprintf("interest=%g\ntotal=%g", interest, p+interest), interest, map[string]any{"total": p + interest})
}

func compoundInterest(ctx context.Context, in registry.Input) (registry.Output, error) {
	p, _ := parseFloatFlag(in, "principal", 0)
	r, _ := parseFloatFlag(in, "rate", 1)
	t, _ := parseFloatFlag(in, "years", 2)
	n, _ := parseFloatFlag(in, "n", -1)
	if toolutil.Flag(in, "n", "") == "" {
		n = 1
	}
	amount := p * math.Pow(1+r/100/n, n*t)
	return numOut(fmt.Sprintf("amount=%g\ninterest=%g", amount, amount-p), amount, map[string]any{"interest": amount - p})
}

func loanCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return emiCalculator(ctx, in)
}

func emiCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	p, _ := parseFloatFlag(in, "principal", 0)
	annual, _ := parseFloatFlag(in, "rate", 1)
	years, _ := parseFloatFlag(in, "years", 2)
	months := years * 12
	r := annual / 100 / 12
	var emi float64
	if r == 0 {
		emi = p / months
	} else {
		emi = p * r * math.Pow(1+r, months) / (math.Pow(1+r, months) - 1)
	}
	return numOut(fmt.Sprintf("emi=%g", emi), emi, map[string]any{"months": months})
}

func mortgageCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return emiCalculator(ctx, in)
}

func cagrCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	begin, _ := parseFloatFlag(in, "begin", 0)
	end, _ := parseFloatFlag(in, "end", 1)
	years, _ := parseFloatFlag(in, "years", 2)
	if begin <= 0 || years <= 0 {
		return registry.Output{}, fmt.Errorf("invalid inputs")
	}
	cagr := math.Pow(end/begin, 1/years) - 1
	return numOut(fmt.Sprintf("cagr=%g%%", cagr*100), cagr*100, nil)
}

func roiCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	gain, _ := parseFloatFlag(in, "gain", 0)
	cost, _ := parseFloatFlag(in, "cost", 1)
	if cost == 0 {
		return registry.Output{}, fmt.Errorf("division by zero")
	}
	roi := (gain - cost) / cost * 100
	return numOut(fmt.Sprintf("roi=%g%%", roi), roi, nil)
}

func ruleOf72(ctx context.Context, in registry.Input) (registry.Output, error) {
	rate, err := parseFloatFlag(in, "rate", 0)
	if err != nil || rate == 0 {
		return registry.Output{}, fmt.Errorf("need --rate")
	}
	years := 72 / rate
	return numOut(fmt.Sprintf("years=%g", years), years, nil)
}

func savingsGoal(ctx context.Context, in registry.Input) (registry.Output, error) {
	goal, _ := parseFloatFlag(in, "goal", 0)
	monthly, _ := parseFloatFlag(in, "monthly", 1)
	if monthly <= 0 {
		return registry.Output{}, fmt.Errorf("invalid --monthly")
	}
	months := math.Ceil(goal / monthly)
	return numOut(fmt.Sprintf("months=%g", months), months, nil)
}

func sipCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	monthly, _ := parseFloatFlag(in, "monthly", 0)
	rate, _ := parseFloatFlag(in, "rate", 1)
	years, _ := parseFloatFlag(in, "years", 2)
	n := years * 12
	r := rate / 100 / 12
	var fv float64
	if r == 0 {
		fv = monthly * n
	} else {
		fv = monthly * ((math.Pow(1+r, n) - 1) / r) * (1 + r)
	}
	return numOut(fmt.Sprintf("future_value=%g", fv), fv, nil)
}

func inflationCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	amount, _ := parseFloatFlag(in, "amount", 0)
	rate, _ := parseFloatFlag(in, "rate", 1)
	years, _ := parseFloatFlag(in, "years", 2)
	fv := amount * math.Pow(1+rate/100, years)
	return numOut(fmt.Sprintf("future=%g", fv), fv, nil)
}

func salaryCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	annual, _ := parseFloatFlag(in, "annual", 0)
	return registry.Output{
		Stdout:      fmt.Sprintf("monthly=%g\nweekly=%g\nhourly=%g\n", annual/12, annual/52, annual/2080),
		ContentType: "text/plain",
		Meta:        map[string]any{"monthly": annual / 12, "weekly": annual / 52, "hourly": annual / 2080},
	}, nil
}

func freelanceRateCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	annual, _ := parseFloatFlag(in, "annual", 0)
	hours, _ := parseFloatFlag(in, "hours", -1)
	if toolutil.Flag(in, "hours", "") == "" {
		hours = 1000
	}
	rate := annual / hours
	return numOut(fmt.Sprintf("hourly=%g", rate), rate, nil)
}

func fuelCostCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	distance, _ := parseFloatFlag(in, "distance", 0)
	efficiency, _ := parseFloatFlag(in, "efficiency", 1)
	price, _ := parseFloatFlag(in, "price", 2)
	if efficiency == 0 {
		return registry.Output{}, fmt.Errorf("invalid --efficiency")
	}
	cost := distance / efficiency * price
	return numOut(fmt.Sprintf("cost=%g", cost), cost, nil)
}

func electricityCostCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	kwh, _ := parseFloatFlag(in, "kwh", 0)
	rate, _ := parseFloatFlag(in, "rate", 1)
	cost := kwh * rate
	return numOut(fmt.Sprintf("cost=%g", cost), cost, nil)
}

func unitPrice(ctx context.Context, in registry.Input) (registry.Output, error) {
	price, _ := parseFloatFlag(in, "price", 0)
	qty, _ := parseFloatFlag(in, "quantity", 1)
	if qty == 0 {
		return registry.Output{}, fmt.Errorf("invalid --quantity")
	}
	up := price / qty
	return numOut(fmt.Sprintf("unit_price=%g", up), up, nil)
}

func bmiCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	kg, _ := parseFloatFlag(in, "kg", 0)
	cm, _ := parseFloatFlag(in, "cm", 1)
	m := cm / 100
	bmi := kg / (m * m)
	return numOut(fmt.Sprintf("bmi=%g", bmi), bmi, nil)
}

func calorieCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	kg, _ := parseFloatFlag(in, "kg", 0)
	cm, _ := parseFloatFlag(in, "cm", 1)
	age, _ := parseFloatFlag(in, "age", 2)
	sex := strings.ToLower(toolutil.Flag(in, "sex", "m"))
	var bmr float64
	if sex == "f" || sex == "female" {
		bmr = 10*kg + 6.25*cm - 5*age - 161
	} else {
		bmr = 10*kg + 6.25*cm - 5*age + 5
	}
	return numOut(fmt.Sprintf("bmr=%g", bmr), bmr, nil)
}

func paceCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	distance, _ := parseFloatFlag(in, "distance", 0)
	minutes, _ := parseFloatFlag(in, "minutes", 1)
	if distance == 0 {
		return registry.Output{}, fmt.Errorf("invalid --distance")
	}
	pace := minutes / distance
	return numOut(fmt.Sprintf("pace_min_per_unit=%g", pace), pace, nil)
}

func factorialCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, err := parseFloatFlag(in, "n", 0)
	if err != nil {
		s, _ := toolutil.ReadText(in)
		n, err = strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return registry.Output{}, err
		}
	}
	if n < 0 || n != math.Trunc(n) || n > 20 {
		return registry.Output{}, fmt.Errorf("n must be integer 0..20")
	}
	res := 1.0
	for i := 2; i <= int(n); i++ {
		res *= float64(i)
	}
	return numOut(fmt.Sprintf("factorial=%g", res), res, nil)
}

func exponentCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	base, _ := parseFloatFlag(in, "base", 0)
	exp, _ := parseFloatFlag(in, "exp", 1)
	r := math.Pow(base, exp)
	return numOut(fmt.Sprintf("result=%g", r), r, nil)
}

func logarithmCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, _ := parseFloatFlag(in, "n", 0)
	base, _ := parseFloatFlag(in, "base", -1)
	if toolutil.Flag(in, "base", "") == "" {
		base = 10
	}
	r := math.Log(n) / math.Log(base)
	return numOut(fmt.Sprintf("log=%g", r), r, nil)
}

func moduloCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	a, _ := parseFloatFlag(in, "a", 0)
	b, _ := parseFloatFlag(in, "b", 1)
	if b == 0 {
		return registry.Output{}, fmt.Errorf("division by zero")
	}
	r := math.Mod(a, b)
	return numOut(fmt.Sprintf("mod=%g", r), r, nil)
}

func gcdLCM(ctx context.Context, in registry.Input) (registry.Output, error) {
	a, _ := parseFloatFlag(in, "a", 0)
	b, _ := parseFloatFlag(in, "b", 1)
	ai, bi := int64(a), int64(b)
	g := gcd(ai, bi)
	l := ai / g * bi
	if l < 0 {
		l = -l
	}
	return registry.Output{Stdout: fmt.Sprintf("gcd=%d\nlcm=%d\n", g, l), ContentType: "text/plain", Meta: map[string]any{"gcd": g, "lcm": l}}, nil
}

func gcd(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func primeChecker(ctx context.Context, in registry.Input) (registry.Output, error) {
	n, err := parseFloatFlag(in, "n", 0)
	if err != nil {
		s, _ := toolutil.ReadText(in)
		n, err = strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return registry.Output{}, err
		}
	}
	ni := int64(n)
	prime := ni > 1
	for i := int64(2); i*i <= ni; i++ {
		if ni%i == 0 {
			prime = false
			break
		}
	}
	return registry.Output{Stdout: fmt.Sprintf("prime=%v\n", prime), ContentType: "text/plain", Meta: map[string]any{"prime": prime, "n": ni}}, nil
}

func quadraticSolver(ctx context.Context, in registry.Input) (registry.Output, error) {
	a, _ := parseFloatFlag(in, "a", 0)
	b, _ := parseFloatFlag(in, "b", 1)
	c, _ := parseFloatFlag(in, "c", 2)
	disc := b*b - 4*a*c
	if a == 0 {
		return registry.Output{}, fmt.Errorf("a must be non-zero")
	}
	if disc < 0 {
		return registry.Output{Stdout: "no real roots\n", ContentType: "text/plain", Meta: map[string]any{"discriminant": disc}}, nil
	}
	r1 := (-b + math.Sqrt(disc)) / (2 * a)
	r2 := (-b - math.Sqrt(disc)) / (2 * a)
	return registry.Output{Stdout: fmt.Sprintf("r1=%g\nr2=%g\n", r1, r2), ContentType: "text/plain", Meta: map[string]any{"r1": r1, "r2": r2}}, nil
}

func proportionCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	a, _ := parseFloatFlag(in, "a", 0)
	b, _ := parseFloatFlag(in, "b", 1)
	c, _ := parseFloatFlag(in, "c", 2)
	if b == 0 {
		return registry.Output{}, fmt.Errorf("division by zero")
	}
	x := c * b / a
	if toolutil.Flag(in, "solve", "x") == "x" && a != 0 {
		x = b * c / a
	}
	return numOut(fmt.Sprintf("x=%g", x), x, nil)
}

func ratioCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	a, _ := parseFloatFlag(in, "a", 0)
	b, _ := parseFloatFlag(in, "b", 1)
	g := gcd(int64(a), int64(b))
	return registry.Output{Stdout: fmt.Sprintf("%d:%d\n", int64(a)/g, int64(b)/g), ContentType: "text/plain"}, nil
}

func fractionCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	op := toolutil.Flag(in, "op", "add")
	a, _ := strconv.ParseInt(toolutil.Flag(in, "a", "1"), 10, 64)
	b, _ := strconv.ParseInt(toolutil.Flag(in, "b", "2"), 10, 64)
	c, _ := strconv.ParseInt(toolutil.Flag(in, "c", "1"), 10, 64)
	d, _ := strconv.ParseInt(toolutil.Flag(in, "d", "3"), 10, 64)
	var num, den int64
	switch op {
	case "add":
		num, den = a*d+c*b, b*d
	case "sub":
		num, den = a*d-c*b, b*d
	case "mul":
		num, den = a*c, b*d
	case "div":
		num, den = a*d, b*c
	default:
		return registry.Output{}, fmt.Errorf("unsupported --op")
	}
	g := gcd(num, den)
	num /= g
	den /= g
	return registry.Output{Stdout: fmt.Sprintf("%d/%d\n", num, den), ContentType: "text/plain"}, nil
}

func scientificCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	s = strings.TrimSpace(s)
	parts := strings.Fields(s)
	if len(parts) == 3 {
		a, err1 := strconv.ParseFloat(parts[0], 64)
		b, err2 := strconv.ParseFloat(parts[2], 64)
		if err1 != nil || err2 != nil {
			return registry.Output{}, fmt.Errorf("invalid expression")
		}
		var r float64
		switch parts[1] {
		case "+":
			r = a + b
		case "-":
			r = a - b
		case "*":
			r = a * b
		case "/":
			if b == 0 {
				return registry.Output{}, fmt.Errorf("division by zero")
			}
			r = a / b
		case "^":
			r = math.Pow(a, b)
		default:
			return registry.Output{}, fmt.Errorf("unsupported op")
		}
		return numOut(fmt.Sprintf("%g", r), r, nil)
	}
	return registry.Output{}, fmt.Errorf("expected: a op b")
}

func scientificCalculatorPro(ctx context.Context, in registry.Input) (registry.Output, error) {
	return scientificCalculator(ctx, in)
}

func readFloats(in registry.Input) ([]float64, error) {
	if v := toolutil.Flag(in, "values", ""); v != "" {
		return readFloatList(v)
	}
	s, err := toolutil.ReadText(in)
	if err != nil {
		return nil, err
	}
	return readFloatList(s)
}

func readFloatList(s string) ([]float64, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t'
	})
	if len(fields) == 0 {
		return nil, fmt.Errorf("no numbers")
	}
	out := make([]float64, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, nil
}
