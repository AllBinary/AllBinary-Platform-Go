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

type CompositeSound struct {
javaDesktopSelf any

    Sound
}

// The Java class CompositeSound has subclasses so its variables are this interface
type ICompositeSound interface {
    ISound
    CompositeSound_() *CompositeSound
    Init()
}

func (this *CompositeSound) CompositeSound_() *CompositeSound {
    return this
}



func NewCompositeSound(resource string) *CompositeSound {
javaObject := new(CompositeSound)
 return JavaInit_NewCompositeSound(javaObject, javaObject, resource) }
func JavaInit_NewCompositeSound(this *CompositeSound, javaSelf any, resource string) *CompositeSound {
this.javaDesktopSelf = javaSelf

    
        JavaInit_NewSound(&this.Sound, javaSelf, resource)
    return this
}


// throws Exception
func (this *CompositeSound) Init() {
        this.SetPlayerP(NewPlayerComposite(AllBinaryMediaManager_CreatePlayer(this.GetResource()), 570))
}

func (this *CompositeSound) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CompositeSound) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
