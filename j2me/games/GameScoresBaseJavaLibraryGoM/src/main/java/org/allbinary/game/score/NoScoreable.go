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

type NoScoreable struct {
    Scoreable
}

var NoScoreable_SINGLETON *NoScoreable 


func NoScoreable_GetInstance() *NoScoreable {
NoScoreable_EnsureInitialized()

        return (*NoScoreable_SINGLETON_Access())
}


func NewNoScoreable() *NoScoreable {
javaObject := new(NoScoreable)
 return JavaInit_NewNoScoreable(javaObject, javaObject) }
func JavaInit_NewNoScoreable(this *NoScoreable, javaSelf any) *NoScoreable {
NoScoreable_EnsureInitialized()

    
        JavaInit_NewScoreable(&this.Scoreable, javaSelf, 0)
    return this
}


func (this *NoScoreable) AddPoints(points int) {
}


func (this *NoScoreable) RemovePoints(points int) {
}

var NoScoreable_classInit JavaClassInit
func NoScoreable_EnsureInitialized() {
NoScoreable_classInit.Ensure(func() {
NoScoreable_SINGLETON = NewNoScoreable()
})
}
func NoScoreable_SINGLETON_Access() **NoScoreable { NoScoreable_EnsureInitialized(); return &NoScoreable_SINGLETON }
