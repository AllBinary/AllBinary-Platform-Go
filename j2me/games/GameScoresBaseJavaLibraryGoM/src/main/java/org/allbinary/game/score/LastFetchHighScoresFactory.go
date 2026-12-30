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

type LastFetchHighScoresFactory struct {
    HighScoresArray []IHighScores
}

var LastFetchHighScoresFactory_Instance any 

func (this *LastFetchHighScoresFactory) initFields() {
    this.HighScoresArray = NoHighScoresFactory_GetInstance().NO_HIGH_SCORES
}

func NewLastFetchHighScoresFactory() *LastFetchHighScoresFactory {
javaObject := new(LastFetchHighScoresFactory)
 return JavaInit_NewLastFetchHighScoresFactory(javaObject, javaObject) }
func JavaInit_NewLastFetchHighScoresFactory(this *LastFetchHighScoresFactory, javaSelf any) *LastFetchHighScoresFactory {
LastFetchHighScoresFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func LastFetchHighScoresFactory_GetInstance() *LastFetchHighScoresFactory {
LastFetchHighScoresFactory_EnsureInitialized()

        if (*LastFetchHighScoresFactory_Instance_Access()) == NullUtil_GetInstance().NULL_OBJECT {
            (*LastFetchHighScoresFactory_Instance_Access()) = NewLastFetchHighScoresFactory()
        }
        return func() *LastFetchHighScoresFactory { value := any((*LastFetchHighScoresFactory_Instance_Access())); if value == nil { var zero *LastFetchHighScoresFactory; return zero }; return value.(*LastFetchHighScoresFactory) }()
}

var LastFetchHighScoresFactory_classInit JavaClassInit
func LastFetchHighScoresFactory_EnsureInitialized() {
LastFetchHighScoresFactory_classInit.Ensure(func() {
LastFetchHighScoresFactory_Instance = NullUtil_GetInstance().NULL_OBJECT
})
}
func LastFetchHighScoresFactory_Instance_Access() *any { LastFetchHighScoresFactory_EnsureInitialized(); return &LastFetchHighScoresFactory_Instance }
