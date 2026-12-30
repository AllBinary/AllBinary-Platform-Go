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

type NullPaintable struct {
    Paintable
}

var NullPaintable_SINGLETON *NullPaintable 


func NewNullPaintable() *NullPaintable {
javaObject := new(NullPaintable)
 return JavaInit_NewNullPaintable(javaObject, javaObject) }
func JavaInit_NewNullPaintable(this *NullPaintable, javaSelf any) *NullPaintable {
NullPaintable_EnsureInitialized()

    
    JavaInit_NewPaintable(&this.Paintable, javaSelf)
    return this
}


func NullPaintable_GetInstance() IPaintable {
NullPaintable_EnsureInitialized()

        return (*NullPaintable_SINGLETON_Access())
}


var NullPaintable_classInit JavaClassInit
func NullPaintable_EnsureInitialized() {
NullPaintable_classInit.Ensure(func() {
NullPaintable_SINGLETON = NewNullPaintable()
})
}
func NullPaintable_SINGLETON_Access() **NullPaintable { NullPaintable_EnsureInitialized(); return &NullPaintable_SINGLETON }
