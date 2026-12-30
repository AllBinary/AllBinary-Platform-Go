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

type RectangleFactory struct {
}

var RectangleFactory_SINGLETON *Rectangle 
var RectangleFactory_ARRAY_OF_ARRAYS [][]*Rectangle 

func NewRectangleFactory() *RectangleFactory {
javaObject := new(RectangleFactory)
 return JavaInit_NewRectangleFactory(javaObject, javaObject) }
func JavaInit_NewRectangleFactory(this *RectangleFactory, javaSelf any) *RectangleFactory {
RectangleFactory_EnsureInitialized()

    
    return this
}


var RectangleFactory_classInit JavaClassInit
func RectangleFactory_EnsureInitialized() {
RectangleFactory_classInit.Ensure(func() {
RectangleFactory_SINGLETON = NewRectangle(PointFactory_GetInstance().ZERO_ZERO, 0, 0)
RectangleFactory_ARRAY_OF_ARRAYS = func() [][]*Rectangle { array := make([][]*Rectangle, 0); for index := range array { array[index] = make([]*Rectangle, 0) }; return array }()
})
}
func RectangleFactory_SINGLETON_Access() **Rectangle { RectangleFactory_EnsureInitialized(); return &RectangleFactory_SINGLETON }
func RectangleFactory_ARRAY_OF_ARRAYS_Access() *[][]*Rectangle { RectangleFactory_EnsureInitialized(); return &RectangleFactory_ARRAY_OF_ARRAYS }
