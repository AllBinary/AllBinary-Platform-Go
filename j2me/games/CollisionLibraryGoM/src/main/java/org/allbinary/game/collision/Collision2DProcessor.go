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

type Collision2DProcessor struct {
    CollisionProcessor
}


func NewCollision2DProcessor() *Collision2DProcessor {
javaObject := new(Collision2DProcessor)
 return JavaInit_NewCollision2DProcessor(javaObject, javaObject) }
func JavaInit_NewCollision2DProcessor(this *Collision2DProcessor, javaSelf any) *Collision2DProcessor {
    
    JavaInit_NewCollisionProcessor(&this.CollisionProcessor, javaSelf)
    return this
}


func (this *Collision2DProcessor) IsCollision(myLayer IAllBinaryLayer, myLayer2 IAllBinaryLayer) bool {
myLayer = JavaDesktopDynamic(myLayer)

myLayer2 = JavaDesktopDynamic(myLayer2)

        if myLayer2.GetXP() >= myLayer.GetX2() || myLayer2.GetYP() >= myLayer.GetY2() || myLayer2.GetX2() <= myLayer.GetXP() || myLayer2.GetY2() <= myLayer.GetYP() {
            return false
        } else {
            return true
        }
    panic("unreachable")
}
