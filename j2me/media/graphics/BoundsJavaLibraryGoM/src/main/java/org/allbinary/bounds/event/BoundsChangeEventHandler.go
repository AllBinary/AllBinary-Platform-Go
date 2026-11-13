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

type BoundsChangeEventHandler struct {
    BasicEventHandler
}

var BoundsChangeEventHandler_SINGLETON IBasicEventHandler = NewBoundsChangeEventHandler()


func NewBoundsChangeEventHandler() *BoundsChangeEventHandler {
    this := &BoundsChangeEventHandler{}
    this.BasicEventHandler = *NewBasicEventHandler()
    return this
}


func BoundsChangeEventHandler_GetInstance() IBasicEventHandler {
        return BoundsChangeEventHandler_SINGLETON
}


// throws Exception
func (this *BoundsChangeEventHandler) Process(eventObject IAllBinaryEventObject, eventListenerInterface EventListenerInterface) {
        var boundsChangeEventListener BoundsChangeEventListener = func() BoundsChangeEventListener { value := any(eventListenerInterface); if value == nil { var zero BoundsChangeEventListener; return zero }; return value.(BoundsChangeEventListener) }(); _ = boundsChangeEventListener
        boundsChangeEventListener.OnBoundsChangeEvent(func() *BoundsChangeEvent { value := any(eventObject); if value == nil { var zero *BoundsChangeEvent; return zero }; return value.(*BoundsChangeEvent) }())
}

