package business

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func f(in registry.Input, key string, def float64) float64 {
	v := toolutil.Flag(in, key, "")
	if v == "" {
		return def
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return n
}

func outNum(label string, result float64, meta map[string]any) (registry.Output, error) {
	if meta == nil {
		meta = map[string]any{}
	}
	meta["result"] = result
	return registry.Output{Stdout: label + "\n", ContentType: "text/plain", Meta: meta}, nil
}

func breakEvenCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	fixed := f(in, "fixed", 0)
	price := f(in, "price", 0)
	variable := f(in, "variable", 0)
	if price <= variable {
		return registry.Output{}, fmt.Errorf("price must exceed variable cost")
	}
	units := fixed / (price - variable)
	return outNum(fmt.Sprintf("break_even_units=%g", units), units, nil)
}

func commissionCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	sales := f(in, "sales", 0)
	rate := f(in, "rate", 0)
	commission := sales * rate / 100
	return outNum(fmt.Sprintf("commission=%g", commission), commission, nil)
}

func conversionRate(ctx context.Context, in registry.Input) (registry.Output, error) {
	conversions := f(in, "conversions", 0)
	visitors := f(in, "visitors", 0)
	if visitors == 0 {
		return registry.Output{}, fmt.Errorf("visitors must be > 0")
	}
	rate := conversions / visitors * 100
	return outNum(fmt.Sprintf("conversion_rate=%g%%", rate), rate, nil)
}

func cpcCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	cost := f(in, "cost", 0)
	clicks := f(in, "clicks", 0)
	if clicks == 0 {
		return registry.Output{}, fmt.Errorf("clicks must be > 0")
	}
	cpc := cost / clicks
	return outNum(fmt.Sprintf("cpc=%g", cpc), cpc, nil)
}

func cpmCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	cost := f(in, "cost", 0)
	impressions := f(in, "impressions", 0)
	if impressions == 0 {
		return registry.Output{}, fmt.Errorf("impressions must be > 0")
	}
	cpm := cost / impressions * 1000
	return outNum(fmt.Sprintf("cpm=%g", cpm), cpm, nil)
}

func ctrCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	clicks := f(in, "clicks", 0)
	impressions := f(in, "impressions", 0)
	if impressions == 0 {
		return registry.Output{}, fmt.Errorf("impressions must be > 0")
	}
	ctr := clicks / impressions * 100
	return outNum(fmt.Sprintf("ctr=%g%%", ctr), ctr, nil)
}

func markupCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	cost := f(in, "cost", 0)
	markup := f(in, "markup", 0)
	price := cost * (1 + markup/100)
	return outNum(fmt.Sprintf("price=%g", price), price, nil)
}

func profitMargin(ctx context.Context, in registry.Input) (registry.Output, error) {
	revenue := f(in, "revenue", 0)
	cost := f(in, "cost", 0)
	if revenue == 0 {
		return registry.Output{}, fmt.Errorf("revenue must be > 0")
	}
	margin := (revenue - cost) / revenue * 100
	return outNum(fmt.Sprintf("margin=%g%%", margin), margin, nil)
}

func revenueCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	price := f(in, "price", 0)
	units := f(in, "units", 0)
	rev := price * units
	return outNum(fmt.Sprintf("revenue=%g", rev), rev, nil)
}

func roasCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	revenue := f(in, "revenue", 0)
	spend := f(in, "spend", 0)
	if spend == 0 {
		return registry.Output{}, fmt.Errorf("spend must be > 0")
	}
	roas := revenue / spend
	return outNum(fmt.Sprintf("roas=%g", roas), roas, nil)
}

func invoiceHours(ctx context.Context, in registry.Input) (registry.Output, error) {
	hours := f(in, "hours", 0)
	rate := f(in, "rate", 0)
	total := hours * rate
	return outNum(fmt.Sprintf("total=%g", total), total, map[string]any{"hours": hours, "rate": rate})
}

func docLines(title string, in registry.Input) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n", title)
	if v := toolutil.Flag(in, "to", ""); v != "" {
		fmt.Fprintf(&b, "To: %s\n", v)
	}
	if v := toolutil.Flag(in, "from", ""); v != "" {
		fmt.Fprintf(&b, "From: %s\n", v)
	}
	if v := toolutil.Flag(in, "date", ""); v != "" {
		fmt.Fprintf(&b, "Date: %s\n", v)
	}
	if v := toolutil.Flag(in, "number", ""); v != "" {
		fmt.Fprintf(&b, "Number: %s\n", v)
	}
	items := toolutil.Flag(in, "items", "")
	if items == "" {
		if s, err := toolutil.ReadText(in); err == nil {
			items = s
		}
	}
	if items != "" {
		b.WriteString("\nItems:\n")
		for _, line := range strings.Split(items, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fmt.Fprintf(&b, "- %s\n", line)
		}
	}
	total := toolutil.Flag(in, "total", "")
	if total != "" {
		fmt.Fprintf(&b, "\nTotal: %s\n", total)
	}
	return b.String()
}

func invoiceGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Invoice", in), ContentType: "text/markdown"}, nil
}
func proformaInvoice(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Proforma Invoice", in), ContentType: "text/markdown"}, nil
}
func receiptGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Receipt", in), ContentType: "text/markdown"}, nil
}
func quoteGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Quote", in), ContentType: "text/markdown"}, nil
}
func purchaseOrder(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Purchase Order", in), ContentType: "text/markdown"}, nil
}
func packingSlip(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Packing Slip", in), ContentType: "text/markdown"}, nil
}
func creditNote(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Credit Note", in), ContentType: "text/markdown"}, nil
}
func expenseReport(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Expense Report", in), ContentType: "text/markdown"}, nil
}
func billGenerator(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: docLines("Bill", in), ContentType: "text/markdown"}, nil
}
