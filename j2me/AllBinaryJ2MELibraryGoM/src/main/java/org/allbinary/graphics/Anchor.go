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

type Anchor struct {
}

var Anchor_TOP_LEFT int 

func NewAnchor() *Anchor {
javaObject := new(Anchor)
 return JavaInit_NewAnchor(javaObject, javaObject) }
func JavaInit_NewAnchor(this *Anchor, javaSelf any) *Anchor {
Anchor_EnsureInitialized()

    
    return this
}


var Anchor_classInit JavaClassInit
func Anchor_EnsureInitialized() {
Anchor_classInit.Ensure(func() {
Anchor_TOP_LEFT = Graphics_TOP & Graphics_LEFT
})
}
func Anchor_TOP_LEFT_Access() *int { Anchor_EnsureInitialized(); return &Anchor_TOP_LEFT }
