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

type SelectedRTSLayersPlayerGameInputProcessor struct {
javaDesktopSelf any

    GameInputProcessor
    SelectedRTSLayersPlayerGameInput *SelectedRTSLayersPlayerGameInput
}

// The Java class SelectedRTSLayersPlayerGameInputProcessor has subclasses so its variables are this interface
type ISelectedRTSLayersPlayerGameInputProcessor interface {
    IGameInputProcessor
    SelectedRTSLayersPlayerGameInputProcessor_() *SelectedRTSLayersPlayerGameInputProcessor
}

func (this *SelectedRTSLayersPlayerGameInputProcessor) SelectedRTSLayersPlayerGameInputProcessor_() *SelectedRTSLayersPlayerGameInputProcessor {
    return this
}


func (this *SelectedRTSLayersPlayerGameInputProcessor) initFields() {
    
}


func NewSelectedRTSLayersPlayerGameInputProcessor(selectedRTSLayersPlayerGameInput *SelectedRTSLayersPlayerGameInput) *SelectedRTSLayersPlayerGameInputProcessor {
javaObject := new(SelectedRTSLayersPlayerGameInputProcessor)
 return JavaInit_NewSelectedRTSLayersPlayerGameInputProcessor(javaObject, javaObject, selectedRTSLayersPlayerGameInput) }
func JavaInit_NewSelectedRTSLayersPlayerGameInputProcessor(this *SelectedRTSLayersPlayerGameInputProcessor, javaSelf any, selectedRTSLayersPlayerGameInput *SelectedRTSLayersPlayerGameInput) *SelectedRTSLayersPlayerGameInputProcessor {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewGameInputProcessor(&this.GameInputProcessor, javaSelf)
    this.initFields()
        this.SelectedRTSLayersPlayerGameInput = selectedRTSLayersPlayerGameInput
    return this
}

func (this *SelectedRTSLayersPlayerGameInputProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *SelectedRTSLayersPlayerGameInputProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
