package main

// The order is shared by the travel table and the case file location tags.
// Distances are directional, including the ferry/shipping entries.
const (
	baker = iota
	gallery
	boutique
	yard
	lawyers
	hotel
	bank
	mercantile
	park
	exchange
	cab
	newspaper
	pub
	ferry
	shipping
	placeCount
)

var distances = [placeCount][placeCount]int{
	{0, 14, 54, 76, 28, 28, 45, 55, 50, 51, 44, 58, 79, 100, 103},
	{14, 0, 54, 76, 28, 28, 45, 55, 50, 51, 44, 58, 79, 100, 103},
	{54, 54, 0, 31, 49, 31, 28, 86, 31, 32, 76, 91, 111, 55, 58},
	{76, 76, 31, 0, 72, 53, 50, 107, 54, 55, 101, 115, 135, 33, 36},
	{28, 28, 49, 72, 0, 24, 41, 57, 45, 46, 50, 62, 82, 96, 99},
	{28, 28, 31, 53, 24, 0, 23, 62, 26, 28, 52, 66, 86, 79, 82},
	{45, 45, 28, 50, 41, 23, 0, 77, 13, 15, 67, 81, 101, 75, 78},
	{55, 55, 86, 107, 57, 62, 77, 0, 33, 79, 16, 10, 30, 135, 138},
	{50, 50, 31, 54, 45, 26, 13, 33, 0, 13, 34, 20, 14, 76, 79},
	{51, 51, 32, 55, 46, 28, 15, 79, 13, 0, 72, 86, 106, 79, 82},
	{44, 44, 76, 101, 50, 52, 67, 16, 34, 72, 0, 20, 40, 125, 128},
	{58, 58, 91, 115, 62, 66, 81, 10, 20, 86, 20, 0, 26, 139, 142},
	{79, 79, 111, 135, 82, 86, 101, 30, 14, 106, 40, 26, 0, 158, 161},
	{100, 100, 55, 33, 96, 79, 75, 135, 76, 79, 125, 139, 158, 0, 0},
	{103, 103, 58, 36, 99, 82, 78, 138, 79, 82, 128, 142, 161, 10, 10},
}

var places = [placeCount]struct {
	name, tag string
	aliases   []string
}{
	{"221B Baker Street", "", []string{
		"BAKER",
		"BAKER ST",
		"BAKER ST.",
		"BAKER STREET",
		"221",
		"221 BAKER ST",
		"221 BAKER ST.",
		"221 BAKER STREET",
		"221B",
		"221B BAKER ST",
		"221B BAKER ST.",
		"221B BAKER STREET",
	}},
	{"The Loire Art Gallery", "GALLERY", []string{
		"GALLERY",
		"ART GALLERY",
		"THE ART GALLERY",
		"LOIRE GALLERY",
		"LOIRE ART GALLERY",
		"THE LOIRE ART GALLERY",
		"LOIRE",
		"THE LOIRE",
		"THE LOIRE GALLERY",
	}},
	{"Hillery's Boutique", "BOUTIQUE", []string{
		"BOUTIQUE",
		"THE BOUTIQUE",
		"HILLERY'S BOUTIQUE",
		"HILLERYS BOUTIQUE",
		"HILLERY'S",
		"HILLERYS",
	}},
	{"Scotland Yard", "SCOTLAND", []string{
		"SCOTLAND YARD",
		"THE YARD",
	}},
	{"The Law Offices of Davidson & Sons", "LAWYERS", []string{
		"LAWYERS",
		"THE LAWYERS",
		"DAVIDSON & SONS",
	}},
	{"Dartmouth Hotel", "HOTEL", []string{
		"HOTEL",
		"THE HOTEL",
		"THE DARTMOUTH HOTEL",
		"DARTMOUTH HOTEL",
		"THE DARTMOUTH",
		"DARTMOUTH",
	}},
	{"The Bank of England", "BANK", []string{
		"BANK",
		"THE BANK",
		"BANK OF ENGLAND",
		"THE BANK OF ENGLAND",
	}},
	{"West London Mercantile", "MERCANTILE", []string{
		"MERCANTILE",
		"MERCANTILE CO",
		"MERCANTILE CO.",
		"MERCANTILE COMPANY",
		"THE MERCANTILE",
		"THE MERCANTILE CO",
		"THE MERCANTILE CO.",
		"THE MERCANTILE COMPANY",
		"WEST LONDON MERCANTILE CO",
		"WEST LONDON MERCANTILE CO.",
		"WEST LONDON MERCANTILE COMPANY",
		"LONDON MERCANTILE CO",
		"LONDON MERCANTILE CO.",
		"LONDON MERCANTILE COMPANY",
		"THE WEST LONDON MERCANTILE CO",
		"THE WEST LONDON MERCANTILE CO.",
		"THE WEST LONDON MERCANTILE COMPANY",
		"THE LONDON MERCANTILE CO",
		"THE LONDON MERCANTILE CO.",
		"THE LONDON MERCANTILE COMPANY",
	}},
	{"Seymore Park", "PARK", []string{
		"PARK",
		"THE PARK",
		"SEYMORE PARK",
		"SEYMORE",
	}},
	{"British Stock Exchange", "EXCHANGE", []string{
		"EXCHANGE",
		"THE EXCHANGE",
		"STOCK EXCHANGE",
		"THE STOCK EXCHANGE",
		"STOCK",
		"BRITISH EXCHANGE",
		"BRITISH STOCK EXCHANGE",
		"THE BRITISH STOCK EXCHANGE",
	}},
	{"West London Cab Company", "CAB", []string{
		"CAB",
		"CAB CO",
		"CAB CO.",
		"CAB COMPANY",
		"LONDON CAB",
		"LONDON CAB CO",
		"LONDON CAB CO.",
		"LONDON CAB COMPANY",
		"WEST LONDON CAB",
		"WEST LONDON CAB CO",
		"WEST LONDON CAB CO.",
		"WEST LONDON CAB COMPANY",
		"THE CAB",
		"THE CAB CO",
		"THE CAB CO.",
		"THE CAB COMPANY",
		"THE LONDON CAB",
		"THE LONDON CAB CO",
		"THE LONDON CAB CO.",
		"THE LONDON CAB COMPANY",
		"THE WEST LONDON CAB",
		"THE WEST LONDON CAB CO",
		"THE WEST LONDON CAB CO.",
		"THE WEST LONDON CAB COMPANY",
	}},
	{"West London Tribune", "NEWSPAPER", []string{
		"TRIBUNE",
		"THE TRIBUNE",
		"LONDON TRIBUNE",
		"THE LONDON TRIBUNE",
		"THE WEST LONDON TRIBUNE",
		"WEST LONDON TRIBUNE",
		"NEWSPAPER",
		"THE NEWSPAPER",
		"LONDON NEWSPAPER",
		"THE LONDON NEWSPAPER",
		"THE WEST LONDON NEWSPAPER",
		"WEST LONDON NEWSPAPER",
		"THE WEST LONDON TRIBUNE NEWSPAPER",
		"WEST LONDON TRIBUNE NEWSPAPER",
	}},
	{"West Landing Pub", "PUB", []string{
		"PUB",
		"THE PUB",
		"WEST LANDING PUB",
		"WEST LANDING",
		"THE WEST LANDING PUB",
	}},
	{"Yorkshire Ferry", "FERRY", []string{
		"FERRY",
		"THE FERRY",
		"YORKSHIRE FERRY",
		"THE YORKSHIRE FERRY",
	}},
	{"Britanica Shipping Company", "SHIPPING", []string{
		"SHIPPING CO",
		"SHIPPING CO.",
		"SHIPPING COMPANY",
		"THE SHIPPING CO",
		"THE SHIPPING CO.",
		"THE SHIPPING COMPANY",
		"BRITANICA CO",
		"BRITANICA CO.",
		"BRITANICA COMPANY",
		"THE BRITANICA CO",
		"THE BRITANICA CO.",
		"THE BRITANICA COMPANY",
		"BRITANICA SHIPPING CO",
		"BRITANICA SHIPPING CO.",
		"BRITANICA SHIPPING COMPANY",
		"THE BRITANICA SHIPPING CO",
		"THE BRITANICA SHIPPING CO.",
		"THE BRITANICA SHIPPING COMPANY",
	}},
}
