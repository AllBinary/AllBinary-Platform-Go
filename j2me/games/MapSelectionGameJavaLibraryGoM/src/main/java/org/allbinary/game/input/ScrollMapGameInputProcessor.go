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

type ScrollMapGameInputProcessor struct {
javaDesktopSelf any

    GameInputProcessor
    ScrollMapPlayerGameInput *ScrollMapPlayerGameInput
}

// The Java class ScrollMapGameInputProcessor has subclasses so its variables are this interface
type IScrollMapGameInputProcessor interface {
    IGameInputProcessor
    ScrollMapGameInputProcessor_() *ScrollMapGameInputProcessor
}

func (this *ScrollMapGameInputProcessor) ScrollMapGameInputProcessor_() *ScrollMapGameInputProcessor {
    return this
}


func (this *ScrollMapGameInputProcessor) initFields() {
    
}


func NewScrollMapGameInputProcessor(scrollMapPlayerGameInput *ScrollMapPlayerGameInput) *ScrollMapGameInputProcessor {
javaObject := new(ScrollMapGameInputProcessor)
 return JavaInit_NewScrollMapGameInputProcessor(javaObject, javaObject, scrollMapPlayerGameInput) }
func JavaInit_NewScrollMapGameInputProcessor(this *ScrollMapGameInputProcessor, javaSelf any, scrollMapPlayerGameInput *ScrollMapPlayerGameInput) *ScrollMapGameInputProcessor {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewGameInputProcessor(&this.GameInputProcessor, javaSelf)
    this.initFields()
        this.ScrollMapPlayerGameInput = scrollMapPlayerGameInput
    return this
}

func (this *ScrollMapGameInputProcessor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ScrollMapGameInputProcessor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
