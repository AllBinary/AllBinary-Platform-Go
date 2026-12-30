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

type NullLocationPaintable struct {
    LocationPaintable
}

var NullLocationPaintable_InstanceC *NullLocationPaintable 

func NewNullLocationPaintable() *NullLocationPaintable {
javaObject := new(NullLocationPaintable)
 return JavaInit_NewNullLocationPaintable(javaObject, javaObject) }
func JavaInit_NewNullLocationPaintable(this *NullLocationPaintable, javaSelf any) *NullLocationPaintable {
NullLocationPaintable_EnsureInitialized()

    
    JavaInit_NewLocationPaintable(&this.LocationPaintable, javaSelf)
    return this
}


func NullLocationPaintable_GetInstance() *NullLocationPaintable {
NullLocationPaintable_EnsureInitialized()

        return (*NullLocationPaintable_InstanceC_Access())
}


var NullLocationPaintable_classInit JavaClassInit
func NullLocationPaintable_EnsureInitialized() {
NullLocationPaintable_classInit.Ensure(func() {
NullLocationPaintable_InstanceC = NewNullLocationPaintable()
})
}
func NullLocationPaintable_InstanceC_Access() **NullLocationPaintable { NullLocationPaintable_EnsureInitialized(); return &NullLocationPaintable_InstanceC }
