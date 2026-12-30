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

type NullHighScoresSingletonFactory struct {
}

var NullHighScoresSingletonFactory_SINGLETON IHighScores 

func NewNullHighScoresSingletonFactory() *NullHighScoresSingletonFactory {
javaObject := new(NullHighScoresSingletonFactory)
 return JavaInit_NewNullHighScoresSingletonFactory(javaObject, javaObject) }
func JavaInit_NewNullHighScoresSingletonFactory(this *NullHighScoresSingletonFactory, javaSelf any) *NullHighScoresSingletonFactory {
NullHighScoresSingletonFactory_EnsureInitialized()

    
    return this
}


func NullHighScoresSingletonFactory_GetInstance() IHighScores {
NullHighScoresSingletonFactory_EnsureInitialized()

        return (*NullHighScoresSingletonFactory_SINGLETON_Access())
}

var NullHighScoresSingletonFactory_classInit JavaClassInit
func NullHighScoresSingletonFactory_EnsureInitialized() {
NullHighScoresSingletonFactory_classInit.Ensure(func() {
NullHighScoresSingletonFactory_SINGLETON = NewHighScores(CommonStrings_GetInstance().LOADING, "High Scores Not Loaded", CommonStrings_GetInstance().PERIODS)
})
}
func NullHighScoresSingletonFactory_SINGLETON_Access() *IHighScores { NullHighScoresSingletonFactory_EnsureInitialized(); return &NullHighScoresSingletonFactory_SINGLETON }
