package danfse

// What the DANFSe Especial has of its own, in cm, as in item 3.4.1 of NT
// 008/2026 v1.03.01. The rest of the page is the one of layout.go.

// specialEnvironmentTop is where the type of environment goes, right below the
// sentence that takes the place of the municipality.
const specialEnvironmentTop = 0.90

func specialSheet() sheet {
	return sheet{
		receiptTop:            28.14,
		minComplementaryLines: 3,
		blocks: []sheetBlock{
			{id: blockIdentification, rows: []sheetRow{
				{rowAccessKey, 1.48}, {rowNumber, 2.27}, {rowDPS, 2.96}, {rowStatus, 3.65},
			}},
			{id: blockProvider, rows: []sheetRow{
				{rowTitle, 4.34}, {rowName, 4.99}, {rowAddress, 5.62}, {rowRegimes, 6.28},
			}},
			{id: blockTaker, singleLine: true, rows: []sheetRow{
				{rowTitle, 6.93}, {rowName, 7.57}, {rowAddress, 8.22},
			}},
			{id: blockRecipient, singleLine: true, rows: []sheetRow{
				{rowTitle, 8.87}, {rowName, 9.52}, {rowAddress, 10.16},
			}},
			{id: blockIntermediary, singleLine: true, rows: []sheetRow{
				{rowTitle, 10.82}, {rowName, 11.46}, {rowAddress, 12.11},
			}},
			{id: blockService, rows: []sheetRow{
				{rowTitle, 12.75}, {rowCodeText, 13.40}, {rowActivity, 13.80}, {rowDescription, 14.46},
			}},
			{id: blockProperty, rows: []sheetRow{
				{rowTitle, 15.10}, {rowLease, 15.75}, {rowUnits, 16.40},
			}},
			{id: blockGoods, rows: []sheetRow{
				{rowTitle, 17.05}, {rowGoods, 17.69},
			}},
			{id: blockCondominium, rows: []sheetRow{
				{rowTitle, 18.34}, {rowCharges, 18.99}, {rowDiscounts, 19.64},
			}},
			{id: blockFederal, rows: []sheetRow{
				{rowTitle, 20.28}, {rowSecond, 20.94},
			}},
			{id: blockIBSCBS, rows: []sheetRow{
				{rowTitle, 21.58}, {rowSecond, 22.22}, {rowThird, 22.87}, {rowFourth, 23.52},
			}},
			{id: blockSimples, rows: []sheetRow{
				{rowTitle, 24.17}, {rowSecond, 24.82},
			}},
			{id: blockTotals, rows: []sheetRow{
				{rowTitle, 25.47}, {rowSecond, 26.15},
			}},
			{id: blockComplementary, rows: []sheetRow{
				{rowTitle, 26.84}, {rowText, 27.25},
			}},
		},
	}
}
