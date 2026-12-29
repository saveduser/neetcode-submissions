func isValid(s string) bool {
    if len(s)-1<1{
		return false
	}
	pMap:=map[string]string{
		"}":"{",
		"]":"[",
		")":"(",
	}
	stack:=[]string{}
	
	for _,r:= range s{
		paran:=string(r)
		if pval,e:=pMap[paran];e{
			last:=len(stack)-1
			if last<0{
				return false
			}
			popped:=stack[last]
			stack=stack[:last]
			if popped!=pval{
				return false
			}
		}else{
			stack=append(stack, paran)
		}
		
	}
	return len(stack)==0
}
