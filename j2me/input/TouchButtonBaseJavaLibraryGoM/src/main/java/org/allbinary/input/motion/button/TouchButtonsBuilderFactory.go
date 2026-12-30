/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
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

type TouchButtonsBuilderFactory struct {
javaDesktopSelf any

}

// The Java class TouchButtonsBuilderFactory has subclasses so its variables are this interface
type ITouchButtonsBuilderFactory interface {
    TouchButtonsBuilderFactory_() *TouchButtonsBuilderFactory
    GetInstance() IBaseTouchInput
}

func (this *TouchButtonsBuilderFactory) TouchButtonsBuilderFactory_() *TouchButtonsBuilderFactory {
    return this
}

var TouchButtonsBuilderFactory_NO_TOUCH_BUTTON_BUILDER_FACTORY ITouchButtonsBuilderFactory 

func NewTouchButtonsBuilderFactory() *TouchButtonsBuilderFactory {
javaObject := new(TouchButtonsBuilderFactory)
 return JavaInit_NewTouchButtonsBuilderFactory(javaObject, javaObject) }
func JavaInit_NewTouchButtonsBuilderFactory(this *TouchButtonsBuilderFactory, javaSelf any) *TouchButtonsBuilderFactory {
this.javaDesktopSelf = javaSelf

TouchButtonsBuilderFactory_EnsureInitialized()

    
    return this
}


func (this *TouchButtonsBuilderFactory) GetInstance() IBaseTouchInput {
        return NoButtonsTouchInputFactory_GetInstance()
}

var TouchButtonsBuilderFactory_classInit JavaClassInit
func TouchButtonsBuilderFactory_EnsureInitialized() {
TouchButtonsBuilderFactory_classInit.Ensure(func() {
TouchButtonsBuilderFactory_NO_TOUCH_BUTTON_BUILDER_FACTORY = NewTouchButtonsBuilderFactory()
})
}
func TouchButtonsBuilderFactory_NO_TOUCH_BUTTON_BUILDER_FACTORY_Access() *ITouchButtonsBuilderFactory { TouchButtonsBuilderFactory_EnsureInitialized(); return &TouchButtonsBuilderFactory_NO_TOUCH_BUTTON_BUILDER_FACTORY }

func (this *TouchButtonsBuilderFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *TouchButtonsBuilderFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
