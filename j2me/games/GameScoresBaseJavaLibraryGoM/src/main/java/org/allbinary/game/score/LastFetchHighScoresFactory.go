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

var LastFetchHighScoresFactory_Instance any = NullUtil_GetInstance().NULL_OBJECT

func (this *LastFetchHighScoresFactory) initFields() {
    this.HighScoresArray = NoHighScoresFactory_GetInstance().NO_HIGH_SCORES
}

func NewLastFetchHighScoresFactory() *LastFetchHighScoresFactory {
    this := &LastFetchHighScoresFactory{}
    this.initFields()
    return this
}


func LastFetchHighScoresFactory_GetInstance() *LastFetchHighScoresFactory {
        if LastFetchHighScoresFactory_Instance == NullUtil_GetInstance().NULL_OBJECT {
            LastFetchHighScoresFactory_Instance = NewLastFetchHighScoresFactory()
        }
        return func() *LastFetchHighScoresFactory { value := any(LastFetchHighScoresFactory_Instance); if value == nil { var zero *LastFetchHighScoresFactory; return zero }; return value.(*LastFetchHighScoresFactory) }()
}

