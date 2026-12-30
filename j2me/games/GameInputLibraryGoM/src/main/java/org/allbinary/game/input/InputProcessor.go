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

type InputProcessor struct {
javaDesktopSelf any

    GameInputStrings *GameInputStrings
}

// The Java class InputProcessor has subclasses so its variables are this interface
type IInputProcessor interface {
    InputProcessor_() *InputProcessor
    KeyPressedByDevice(keyCode int, deviceId int)
    KeyReleasedByDevice(canvas ICanvas, keyCode int, deviceId int)
}

func (this *InputProcessor) InputProcessor_() *InputProcessor {
    return this
}


func (this *InputProcessor) initFields() {
    this.GameInputStrings = GameInputStrings_GetInstance()
}

func NewInputProcessor() *InputProcessor {
javaObject := new(InputProcessor)
 return JavaInit_NewInputProcessor(javaObject, javaObject) }
func JavaInit_NewInputProcessor(this *InputProcessor, javaSelf any) *InputProcessor {
this.javaDesktopSelf = javaSelf

    
    this.initFields()
    return this
}


func (this *InputProcessor) KeyPressedByDevice(keyCode int, deviceId int) {
}


func (this *InputProcessor) KeyReleasedByDevice(canvas ICanvas, keyCode int, deviceId int) {
canvas = JavaDesktopDynamic(canvas)

}


func (this *InputProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *InputProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
