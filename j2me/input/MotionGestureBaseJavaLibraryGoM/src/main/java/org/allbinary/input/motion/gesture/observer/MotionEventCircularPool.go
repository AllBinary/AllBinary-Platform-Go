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

type MotionEventCircularPool struct {
    MIN int
    EventPool *AllBinaryEventCircularPool
}


func (this *MotionEventCircularPool) initFields() {
    this.MIN = TouchMotionGestureFactory_GetInstance().LAST_MOTION.GetId()
    this.EventPool = NewAllBinaryEventCircularPool((InputFactory_GetInstance().MAX - 1) - this.MIN)
}


func MotionEventCircularPool_CreatePool(id int) *MotionEventCircularPool {
        return NewMotionEventCircularPool(id)
}


func NewMotionEventCircularPool(id int) *MotionEventCircularPool {
javaObject := new(MotionEventCircularPool)
 return JavaInit_NewMotionEventCircularPool(javaObject, javaObject, id) }
func JavaInit_NewMotionEventCircularPool(this *MotionEventCircularPool, javaSelf any, id int) *MotionEventCircularPool {
    
    this.initFields()
        this.EventPool.InitAllBinaryEventCircularPool(NewMotionEventFactory(this.EventPool, id))
    return this
}


// throws Exception
// synchronized
func (this *MotionEventCircularPool) GetInstance(motionGestureInput *MotionGestureInput) *MotionGestureEvent {
        return func() *MotionGestureEvent { value := any(this.EventPool.GetInstance(motionGestureInput.GetId() - this.MIN)); if value == nil { var zero *MotionGestureEvent; return zero }; return value.(*MotionGestureEvent) }()
}

