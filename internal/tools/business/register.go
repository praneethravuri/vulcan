package business

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("break-even-calculator", breakEvenCalculator)
	reg.MustRegister("commission-calculator", commissionCalculator)
	reg.MustRegister("conversion-rate", conversionRate)
	reg.MustRegister("cpc-calculator", cpcCalculator)
	reg.MustRegister("cpm-calculator", cpmCalculator)
	reg.MustRegister("ctr-calculator", ctrCalculator)
	reg.MustRegister("markup-calculator", markupCalculator)
	reg.MustRegister("profit-margin", profitMargin)
	reg.MustRegister("revenue-calculator", revenueCalculator)
	reg.MustRegister("roas-calculator", roasCalculator)
	reg.MustRegister("invoice-hours", invoiceHours)
	reg.MustRegister("invoice-generator", invoiceGenerator)
	reg.MustRegister("proforma-invoice", proformaInvoice)
	reg.MustRegister("receipt-generator", receiptGenerator)
	reg.MustRegister("quote-generator", quoteGenerator)
	reg.MustRegister("purchase-order", purchaseOrder)
	reg.MustRegister("packing-slip", packingSlip)
	reg.MustRegister("credit-note", creditNote)
	reg.MustRegister("expense-report", expenseReport)
	reg.MustRegister("bill-generator", billGenerator)
}
