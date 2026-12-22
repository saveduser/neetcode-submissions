type DynamicArray struct {
	capacity int
	values []int
}

func NewDynamicArray(capacity int) *DynamicArray {
	return &DynamicArray{
		capacity: capacity,
		values:   make([]int, 0, capacity),
	}
}

func (da *DynamicArray) Get(i int) int {
	return da.values[i]
}

func (da *DynamicArray) Set(i int, n int) {
	da.values[i] = n
}

func (da *DynamicArray) Pushback(n int) {
	if len(da.values) == da.capacity {
		da.resize()
	}
	da.values = append(da.values, n)
}

func (da *DynamicArray) Popback() int {
	last := da.values[len(da.values)-1]
	da.values = da.values[:len(da.values)-1]
	return last
}

func (da *DynamicArray) resize() {
	da.capacity = da.capacity * 2
}

func (da *DynamicArray) GetSize() int {
	return len(da.values)
}

func (da *DynamicArray) GetCapacity() int {
	return da.capacity
}
