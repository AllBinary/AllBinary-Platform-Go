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

type GameFeature struct {
javaDesktopSelf any

    Feature
}

// The Java class GameFeature has subclasses so its variables are this interface
type IGameFeature interface {
    IFeature
    GameFeature_() *GameFeature
}

func (this *GameFeature) GameFeature_() *GameFeature {
    return this
}



func NewGameFeature(name string) *GameFeature {
javaObject := new(GameFeature)
 return JavaInit_NewGameFeature(javaObject, javaObject, name) }
func JavaInit_NewGameFeature(this *GameFeature, javaSelf any, name string) *GameFeature {
this.javaDesktopSelf = javaSelf

    
        JavaInit_NewFeature(&this.Feature, javaSelf, name)
    return this
}

func (this *GameFeature) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *GameFeature) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
