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

type NullInitUpdatePaintable struct {
    InitUpdatePaintable
}

var NullInitUpdatePaintable_SINGLETON *NullInitUpdatePaintable 


func NewNullInitUpdatePaintable() *NullInitUpdatePaintable {
javaObject := new(NullInitUpdatePaintable)
 return JavaInit_NewNullInitUpdatePaintable(javaObject, javaObject) }
func JavaInit_NewNullInitUpdatePaintable(this *NullInitUpdatePaintable, javaSelf any) *NullInitUpdatePaintable {
NullInitUpdatePaintable_EnsureInitialized()

    
    JavaInit_NewInitUpdatePaintable(&this.InitUpdatePaintable, javaSelf)
    return this
}


func NullInitUpdatePaintable_GetInstance() IInitUpdatePaintable {
NullInitUpdatePaintable_EnsureInitialized()

        return (*NullInitUpdatePaintable_SINGLETON_Access())
}


var NullInitUpdatePaintable_classInit JavaClassInit
func NullInitUpdatePaintable_EnsureInitialized() {
NullInitUpdatePaintable_classInit.Ensure(func() {
NullInitUpdatePaintable_SINGLETON = NewNullInitUpdatePaintable()
})
}
func NullInitUpdatePaintable_SINGLETON_Access() **NullInitUpdatePaintable { NullInitUpdatePaintable_EnsureInitialized(); return &NullInitUpdatePaintable_SINGLETON }
