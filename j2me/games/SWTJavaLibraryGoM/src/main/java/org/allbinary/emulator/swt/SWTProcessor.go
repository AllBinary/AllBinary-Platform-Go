/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type SWTProcessor struct {
javaDesktopSelf any

    Runnable Runnable
}

// The Java class SWTProcessor has subclasses so its variables are this interface
type ISWTProcessor interface {
    SWTProcessor_() *SWTProcessor
    Process(display *EclipseDisplay)
}

func (this *SWTProcessor) SWTProcessor_() *SWTProcessor {
    return this
}

var SWTProcessor_Instance ISWTProcessor 

func (this *SWTProcessor) initFields() {
    this.Runnable = NullRunnable_GetInstance()
}


func SWTProcessor_GetInstance() ISWTProcessor {
SWTProcessor_EnsureInitialized()

        return (*SWTProcessor_Instance_Access())
}


func NewSWTProcessor() *SWTProcessor {
javaObject := new(SWTProcessor)
 return JavaInit_NewSWTProcessor(javaObject, javaObject) }
func JavaInit_NewSWTProcessor(this *SWTProcessor, javaSelf any) *SWTProcessor {
this.javaDesktopSelf = javaSelf

SWTProcessor_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *SWTProcessor) Process(display *EclipseDisplay) {
        display.Sleep()
}


var SWTProcessor_classInit JavaClassInit
func SWTProcessor_EnsureInitialized() {
SWTProcessor_classInit.Ensure(func() {
SWTProcessor_Instance = NewSWTProcessor()
})
}
func SWTProcessor_Instance_Access() *ISWTProcessor { SWTProcessor_EnsureInitialized(); return &SWTProcessor_Instance }

func (this *SWTProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *SWTProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
