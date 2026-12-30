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

type NoMenuInputProcessor struct {
    BasicMenuInputProcessor
}

var NoMenuInputProcessor_SINGLETON *NoMenuInputProcessor 


func NoMenuInputProcessor_GetInstance() *NoMenuInputProcessor {
NoMenuInputProcessor_EnsureInitialized()

        return (*NoMenuInputProcessor_SINGLETON_Access())
}


func NewNoMenuInputProcessor() *NoMenuInputProcessor {
javaObject := new(NoMenuInputProcessor)
 return JavaInit_NewNoMenuInputProcessor(javaObject, javaObject) }
func JavaInit_NewNoMenuInputProcessor(this *NoMenuInputProcessor, javaSelf any) *NoMenuInputProcessor {
NoMenuInputProcessor_EnsureInitialized()

    
        JavaInit_NewBasicMenuInputProcessor(&this.BasicMenuInputProcessor, javaSelf, BasicArrayListUtil_GetInstance().GetImmutableInstance(), -1, (*NullCanvas_NULL_CANVAS_Access()))
    return this
}


// synchronized
func (this *NoMenuInputProcessor) OnDownGameKeyEvent(gameKeyEvent *GameKeyEvent) {
}


// synchronized
func (this *NoMenuInputProcessor) OnUpGameKeyEvent(gameKeyEvent *GameKeyEvent) {
}


func (this *NoMenuInputProcessor) OnMotionGestureEvent(motionGestureEvent *MotionGestureEvent) {
}


var NoMenuInputProcessor_classInit JavaClassInit
func NoMenuInputProcessor_EnsureInitialized() {
NoMenuInputProcessor_classInit.Ensure(func() {
NoMenuInputProcessor_SINGLETON = NewNoMenuInputProcessor()
})
}
func NoMenuInputProcessor_SINGLETON_Access() **NoMenuInputProcessor { NoMenuInputProcessor_EnsureInitialized(); return &NoMenuInputProcessor_SINGLETON }
