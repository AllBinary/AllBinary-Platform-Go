/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2003 AllBinary 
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

package ag
// GoLazyPackageConverter: moved to the ag Go package (uses ag classes)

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
    . "org/allbinary"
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
var _ = Java_Equals

type RTSPlayerGameInputProcessor struct {
javaDesktopSelf any

    GameInputProcessor
    RtsPlayerGameInput IRTSPlayerGameInput
}

// The Java class RTSPlayerGameInputProcessor has subclasses so its variables are this interface
type IRTSPlayerGameInputProcessor interface {
    IGameInputProcessor
    RTSPlayerGameInputProcessor_() *RTSPlayerGameInputProcessor
}

func (this *RTSPlayerGameInputProcessor) RTSPlayerGameInputProcessor_() *RTSPlayerGameInputProcessor {
    return this
}


func (this *RTSPlayerGameInputProcessor) initFields() {
    
}


func NewRTSPlayerGameInputProcessor(rtsPlayerGameInput IRTSPlayerGameInput) *RTSPlayerGameInputProcessor {
rtsPlayerGameInput = JavaDesktopDynamic(rtsPlayerGameInput)

javaObject := new(RTSPlayerGameInputProcessor)
 return JavaInit_NewRTSPlayerGameInputProcessor(javaObject, javaObject, rtsPlayerGameInput) }
func JavaInit_NewRTSPlayerGameInputProcessor(this *RTSPlayerGameInputProcessor, javaSelf any, rtsPlayerGameInput IRTSPlayerGameInput) *RTSPlayerGameInputProcessor {
this.javaDesktopSelf = javaSelf

rtsPlayerGameInput = JavaDesktopDynamic(rtsPlayerGameInput)

    
    JavaInit_NewGameInputProcessor(&this.GameInputProcessor, javaSelf)
    this.initFields()
        this.RtsPlayerGameInput = rtsPlayerGameInput
    return this
}

func (this *RTSPlayerGameInputProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *RTSPlayerGameInputProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
