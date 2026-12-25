func maxProfit(prices []int) int {
	if len(prices)==0{
		return 0
	}
	minPrice:=prices[0]
	maxProfit:=0
	for i:=1;i<len(prices);i++{
		p:=prices[i]
		profit:= p-minPrice
		if (p<minPrice){
			minPrice=p
		}else if profit>maxProfit{
			maxProfit=profit
		}
	}
	return maxProfit

}
