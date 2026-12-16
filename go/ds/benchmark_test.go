package ds

import (
	"strconv"
	"testing"
)

func BenchmarkStructures(b *testing.B) {
	for _, name := range []string{"Array", "Singly", "Doubly", "Queue", "Stack", "Tree", "Chain", "Linear", "Double"} {
		b.Run(name, func(b *testing.B) {
			const count = 10000
			for i := 0; i < b.N; i++ {
				var a Array[string]
				var s SinglyList[string]
				var d DoublyList[string]
				var q QueueADT
				var st Stack[string]
				var t FullBinaryTree
				var h *ChainTable[string]
				var o *OpenTable[string]
				switch name {
				case "Chain":
					h = NewChainTable[string](16)
				case "Linear":
					o = NewLinearTable[string](16)
				case "Double":
					o = NewDoubleHashTable[string](16)
				}
				for j := 0; j < count; j++ {
					v := strconv.Itoa(j)
					switch name {
					case "Array":
						a.Push(v)
					case "Singly":
						s.PushBack(v)
					case "Doubly":
						d.PushBack(v)
					case "Queue":
						q.Push(v)
					case "Stack":
						st.Push(v)
					case "Tree":
						t.Insert(v)
					case "Chain":
						h.Put(v, v)
					case "Linear", "Double":
						o.Put(v, v)
					}
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*count), "ns/insert")
		})
	}
}
