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

type BasicColorSetUtil struct {
}

// The Java class BasicColorSetUtil has subclasses so its variables are this interface
type IBasicColorSetUtil interface {
    BasicColorSetUtil_() *BasicColorSetUtil
    SetBasicColorP(graphics IGraphics, basicColor *BasicColor)
    SetBasicColorP3(graphics IGraphics, basicColor *BasicColor, value int)
}

func (this *BasicColorSetUtil) BasicColorSetUtil_() *BasicColorSetUtil {
    return this
}

var BasicColorSetUtil_Instance IBasicColorSetUtil 


func BasicColorSetUtil_GetInstance() IBasicColorSetUtil {
BasicColorSetUtil_EnsureInitialized()

        return (*BasicColorSetUtil_Instance_Access())
}


func NewBasicColorSetUtil() *BasicColorSetUtil {
javaObject := new(BasicColorSetUtil)
 return JavaInit_NewBasicColorSetUtil(javaObject, javaObject) }
func JavaInit_NewBasicColorSetUtil(this *BasicColorSetUtil, javaSelf any) *BasicColorSetUtil {
BasicColorSetUtil_EnsureInitialized()

    
    return this
}


func (this *BasicColorSetUtil) SetBasicColorP(graphics IGraphics, basicColor *BasicColor) {
graphics = JavaDesktopDynamic(graphics)

        graphics.SetColor(basicColor.IntValue())
}


func (this *BasicColorSetUtil) SetBasicColorP3(graphics IGraphics, basicColor *BasicColor, value int) {
graphics = JavaDesktopDynamic(graphics)

        graphics.SetColor(value)
}


var BasicColorSetUtil_classInit JavaClassInit
func BasicColorSetUtil_EnsureInitialized() {
BasicColorSetUtil_classInit.Ensure(func() {
BasicColorSetUtil_Instance = NewBasicColorSetUtil()
})
}
func BasicColorSetUtil_Instance_Access() *IBasicColorSetUtil { BasicColorSetUtil_EnsureInitialized(); return &BasicColorSetUtil_Instance }
