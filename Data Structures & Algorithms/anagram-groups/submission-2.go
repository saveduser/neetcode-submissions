func groupAnagrams(strs []string) [][]string {
	//fill the map
	m1:=make(map[string][]string)

	for i:=0;i<len(strs);i++{
		str:=strs[i]
		k1:=[]byte(str)
		slices.Sort(k1)
		key1:=string(k1)
		m1[key1]=append(m1[key1],str)
	
	}
	result := make([][]string, len(m1))

	i:=0
	for _,v:=range m1{
		result[i]=v
		i++
	}
	return result
}
