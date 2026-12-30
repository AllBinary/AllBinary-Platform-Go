/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type CollidableBaseBehaviorFactory struct {
javaDesktopSelf any

}

// Implements CollidableBaseBehaviorFactoryInterface

// The Java class CollidableBaseBehaviorFactory has subclasses so its variables are this interface
type ICollidableBaseBehaviorFactory interface {
    CollidableBaseBehaviorFactory_() *CollidableBaseBehaviorFactory
    CreateBehavior() ICollidableBaseBehavior
}

func (this *CollidableBaseBehaviorFactory) CollidableBaseBehaviorFactory_() *CollidableBaseBehaviorFactory {
    return this
}


func NewCollidableBaseBehaviorFactory() *CollidableBaseBehaviorFactory {
javaObject := new(CollidableBaseBehaviorFactory)
 return JavaInit_NewCollidableBaseBehaviorFactory(javaObject, javaObject) }
func JavaInit_NewCollidableBaseBehaviorFactory(this *CollidableBaseBehaviorFactory, javaSelf any) *CollidableBaseBehaviorFactory {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *CollidableBaseBehaviorFactory) CreateBehavior() ICollidableBaseBehavior {
        panic(errors.New(fmt.Sprint()))
}

func (this *CollidableBaseBehaviorFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *CollidableBaseBehaviorFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
