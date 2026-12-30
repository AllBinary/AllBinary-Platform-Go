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

type PostGameCommandFactory struct {
}

var PostGameCommandFactory_Instance *PostGameCommandFactory 

func NewPostGameCommandFactory() *PostGameCommandFactory {
javaObject := new(PostGameCommandFactory)
 return JavaInit_NewPostGameCommandFactory(javaObject, javaObject) }
func JavaInit_NewPostGameCommandFactory(this *PostGameCommandFactory, javaSelf any) *PostGameCommandFactory {
PostGameCommandFactory_EnsureInitialized()

    
    return this
}


func PostGameCommandFactory_GetInstance() *PostGameCommandFactory {
PostGameCommandFactory_EnsureInitialized()

        return (*PostGameCommandFactory_Instance_Access())
}


func (this *PostGameCommandFactory) AddCommands(canvas IMyCanvas) {
canvas = JavaDesktopDynamic(canvas)

        MultiPlayerGameFeatureFactory_GetInstance().AddCommands(canvas)
}


var PostGameCommandFactory_classInit JavaClassInit
func PostGameCommandFactory_EnsureInitialized() {
PostGameCommandFactory_classInit.Ensure(func() {
PostGameCommandFactory_Instance = NewPostGameCommandFactory()
})
}
func PostGameCommandFactory_Instance_Access() **PostGameCommandFactory { PostGameCommandFactory_EnsureInitialized(); return &PostGameCommandFactory_Instance }
