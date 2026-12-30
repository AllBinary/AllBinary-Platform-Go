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

type Processor struct {
javaDesktopSelf any

}

// The Java class Processor has subclasses so its variables are this interface
type IProcessor interface {
    Processor_() *Processor
    Process()
    Processt(timeDelta int64)
}

func (this *Processor) Processor_() *Processor {
    return this
}

var Processor_SINGLETON IProcessor 

func NewProcessor() *Processor {
javaObject := new(Processor)
 return JavaInit_NewProcessor(javaObject, javaObject) }
func JavaInit_NewProcessor(this *Processor, javaSelf any) *Processor {
this.javaDesktopSelf = javaSelf

Processor_EnsureInitialized()

    
    return this
}


func Processor_GetInstance() IProcessor {
Processor_EnsureInitialized()

        return (*Processor_SINGLETON_Access())
}


// throws Exception
func (this *Processor) Process() {
}


// throws Exception
func (this *Processor) Processt(timeDelta int64) {
}

var Processor_classInit JavaClassInit
func Processor_EnsureInitialized() {
Processor_classInit.Ensure(func() {
Processor_SINGLETON = NewProcessor()
})
}
func Processor_SINGLETON_Access() *IProcessor { Processor_EnsureInitialized(); return &Processor_SINGLETON }

func (this *Processor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *Processor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
