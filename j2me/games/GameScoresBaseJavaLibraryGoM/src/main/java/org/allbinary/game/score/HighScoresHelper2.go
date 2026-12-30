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

type HighScoresHelper2 struct {
    HighScoresHelperBase
    CircularIndexUtil *CircularIndexUtil
    SelectedHighScores IHighScores
}


func (this *HighScoresHelper2) initFields() {
    this.CircularIndexUtil = CircularIndexUtil_CreateInstanceAt(0, 0)
    this.SelectedHighScores = NullHighScoresSingletonFactory_GetInstance()
}

func NewHighScoresHelper2() *HighScoresHelper2 {
javaObject := new(HighScoresHelper2)
 return JavaInit_NewHighScoresHelper2(javaObject, javaObject) }
func JavaInit_NewHighScoresHelper2(this *HighScoresHelper2, javaSelf any) *HighScoresHelper2 {
    
    JavaInit_NewHighScoresHelperBase(&this.HighScoresHelperBase, javaSelf)
    this.initFields()
    return this
}


func (this *HighScoresHelper2) SetSelectedHighScores(selectedHighScores IHighScores) {
selectedHighScores = JavaDesktopDynamic(selectedHighScores)

        this.SelectedHighScores = selectedHighScores
}


func (this *HighScoresHelper2) GetSelectedHighScores() IHighScores {
        return this.SelectedHighScores
}


func (this *HighScoresHelper2) SetHighScoresArray(highScoresArrayP []IHighScores) {
        this.HighScoresHelperBase.SetHighScoresArray(highScoresArrayP)
        this.CircularIndexUtil.SetSize(len(this.HighScoresArrayP))
        this.SelectHighScores()
}


func (this *HighScoresHelper2) SelectHighScores() {
        if len(this.HighScoresArrayP) == 0 {
            this.SetSelectedHighScores(NullHighScoresSingletonFactory_GetInstance())
            return
        }
        this.CircularIndexUtil.Next()
        var highScores IHighScores = this.HighScoresArrayP[this.CircularIndexUtil.GetIndex()]; _ = highScores
        var index int = 0; _ = index
        for highScores.GetTotal() < 1 && index < len(this.HighScoresArrayP) {
            highScores = this.HighScoresArrayP[this.CircularIndexUtil.Next()]
            index++
        }
        this.SetSelectedHighScores(highScores)
}
