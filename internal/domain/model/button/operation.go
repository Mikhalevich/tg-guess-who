package button

type Operation string

const (
	OperationOpenURL Operation = "OpenURL"
)

func (o Operation) String() string {
	return string(o)
}
