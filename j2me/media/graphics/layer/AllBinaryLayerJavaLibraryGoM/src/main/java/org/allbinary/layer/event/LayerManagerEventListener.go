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

type LayerManagerEventListener struct {
javaDesktopSelf any

}

// Implements LayerManagerEventListenerInterface

// The Java class LayerManagerEventListener has subclasses so its variables are this interface
type ILayerManagerEventListener interface {
    LayerManagerEventListener_() *LayerManagerEventListener
    OnEvent(eventObject IAllBinaryEventObject)
    OnCreateLayerManagerEvent(layerManagerEvent *LayerManagerEvent)
    OnDeleteLayerManagerEvent(layerManagerEvent *LayerManagerEvent)
}

func (this *LayerManagerEventListener) LayerManagerEventListener_() *LayerManagerEventListener {
    return this
}


func NewLayerManagerEventListener() *LayerManagerEventListener {
javaObject := new(LayerManagerEventListener)
 return JavaInit_NewLayerManagerEventListener(javaObject, javaObject) }
func JavaInit_NewLayerManagerEventListener(this *LayerManagerEventListener, javaSelf any) *LayerManagerEventListener {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *LayerManagerEventListener) OnEvent(eventObject IAllBinaryEventObject) {
eventObject = JavaDesktopDynamic(eventObject)

}


// throws Exception
func (this *LayerManagerEventListener) OnCreateLayerManagerEvent(layerManagerEvent *LayerManagerEvent) {
}


// throws Exception
func (this *LayerManagerEventListener) OnDeleteLayerManagerEvent(layerManagerEvent *LayerManagerEvent) {
}


func (this *LayerManagerEventListener) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *LayerManagerEventListener) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
