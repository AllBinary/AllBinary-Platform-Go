// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type AnalogLocationInputFactory struct {
    List IBasicArrayList
}

var AnalogLocationInputFactory_Instance *AnalogLocationInputFactory 

func (this *AnalogLocationInputFactory) initFields() {
    this.List = NewBasicArrayListD()
}


func AnalogLocationInputFactory_GetInstance() *AnalogLocationInputFactory {
AnalogLocationInputFactory_EnsureInitialized()

        return (*AnalogLocationInputFactory_Instance_Access())
}


func NewAnalogLocationInputFactory() *AnalogLocationInputFactory {
javaObject := new(AnalogLocationInputFactory)
 return JavaInit_NewAnalogLocationInputFactory(javaObject, javaObject) }
func JavaInit_NewAnalogLocationInputFactory(this *AnalogLocationInputFactory, javaSelf any) *AnalogLocationInputFactory {
AnalogLocationInputFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *AnalogLocationInputFactory) AddPlayer(playerInputId int) {
        var analogLocationInput *AnalogLocationInput = (*AnalogLocationInput_NULL_ANALOG_LOCATION_INPUT_Access()); _ = analogLocationInput
        if playerInputId < this.List.Size() {
            analogLocationInput = func() *AnalogLocationInput { value := any(this.List.Get(playerInputId)); if value == nil { var zero *AnalogLocationInput; return zero }; return value.(*AnalogLocationInput) }()
        }
        if analogLocationInput == (*AnalogLocationInput_NULL_ANALOG_LOCATION_INPUT_Access()) {
            analogLocationInput = NewAnalogLocationInput(playerInputId)
            this.List.Add(analogLocationInput)
        }
}


func (this *AnalogLocationInputFactory) GetInstanceForPlayer(playerInputId int) *AnalogLocationInput {
        return func() *AnalogLocationInput { value := any(this.List.Get(playerInputId)); if value == nil { var zero *AnalogLocationInput; return zero }; return value.(*AnalogLocationInput) }()
}


func (this *AnalogLocationInputFactory) GetList() IBasicArrayList {
        return this.List
}


var AnalogLocationInputFactory_classInit JavaClassInit
func AnalogLocationInputFactory_EnsureInitialized() {
AnalogLocationInputFactory_classInit.Ensure(func() {
AnalogLocationInputFactory_Instance = NewAnalogLocationInputFactory()
})
}
func AnalogLocationInputFactory_Instance_Access() **AnalogLocationInputFactory { AnalogLocationInputFactory_EnsureInitialized(); return &AnalogLocationInputFactory_Instance }
