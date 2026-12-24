func groupAnagrams(strs []string) [][]string {
	//fill the map
	m1:=make(map[string][]string)

	for i:=0;i<len(strs);i++{
		str:=strs[i]
		k1:=[]rune(str)
		slices.Sort(k1)
		key1:=string(k1)
		v,e:=m1[key1];
		if !e{
			m1[key1]=[]string{str}
		}else{
			m1[key1]=append(v,str)
		}
			// for j:=i-1;j>=0;j--{
			// 	revs:=strs[j]
			// 	if len(revs)!=len(str){
			// 		continue
			// 	}
			// 	k2:=[]rune(revs)
			// 	slices.Sort(k2)
			// 	key2:=string(k2)
			// 	v2,e2:=m1[key2];
			// 	if e2 && key2==key1{
			// 		m1[key1]=append(v2,revs)
			// 	}

			// }
		
	}
	result := make([][]string, len(m1))

	i:=0
	for _,v:=range m1{
		result[i]=v
		i++
	}
	// fmt.Printf("%v",m1)
	return result
}
