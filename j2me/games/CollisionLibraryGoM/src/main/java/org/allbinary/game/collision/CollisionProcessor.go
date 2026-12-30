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

type CollisionProcessor struct {
javaDesktopSelf any

}

// The Java class CollisionProcessor has subclasses so its variables are this interface
type ICollisionProcessor interface {
    CollisionProcessor_() *CollisionProcessor
    IsCollision(myLayer IAllBinaryLayer, myLayer2 IAllBinaryLayer) bool
}

func (this *CollisionProcessor) CollisionProcessor_() *CollisionProcessor {
    return this
}


func NewCollisionProcessor() *CollisionProcessor {
javaObject := new(CollisionProcessor)
 return JavaInit_NewCollisionProcessor(javaObject, javaObject) }
func JavaInit_NewCollisionProcessor(this *CollisionProcessor, javaSelf any) *CollisionProcessor {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *CollisionProcessor) IsCollision(myLayer IAllBinaryLayer, myLayer2 IAllBinaryLayer) bool {
myLayer = JavaDesktopDynamic(myLayer)

myLayer2 = JavaDesktopDynamic(myLayer2)

        return false
}

func (this *CollisionProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CollisionProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
