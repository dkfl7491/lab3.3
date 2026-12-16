package ds

import "errors"

type QueueADT struct{ data []string }

func (q *QueueADT) Push(v string) { q.data = append(q.data, v) }
func (q *QueueADT) Get() (string, error) {
	if len(q.data) == 0 {
		return "", errors.New("queue is empty")
	}
	return q.data[0], nil
}
func (q *QueueADT) Pop() (string, error) {
	v, e := q.Get()
	if e == nil {
		q.data[0] = ""
		q.data = q.data[1:]
	}
	return v, e
}
func (q *QueueADT) Values() []string { return append([]string(nil), q.data...) }
