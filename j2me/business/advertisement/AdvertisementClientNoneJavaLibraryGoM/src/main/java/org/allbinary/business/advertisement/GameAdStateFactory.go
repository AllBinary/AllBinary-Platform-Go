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

type GameAdStateFactory struct {
    GameAdStateArray []*GameAdState
    GameAdState *GameAdState
}

// Implements GameAdStateFactoryInterface

var GameAdStateFactory_Instance *GameAdStateFactory 

func (this *GameAdStateFactory) initFields() {
    this.GameAdStateArray = []*GameAdState{NewGameAdState(NewAppNameLicensingAdConfiguration())}
    this.GameAdState = this.GameAdStateArray[0]
}

func NewGameAdStateFactory() *GameAdStateFactory {
javaObject := new(GameAdStateFactory)
 return JavaInit_NewGameAdStateFactory(javaObject, javaObject) }
func JavaInit_NewGameAdStateFactory(this *GameAdStateFactory, javaSelf any) *GameAdStateFactory {
GameAdStateFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func GameAdStateFactory_GetInstance() *GameAdStateFactory {
GameAdStateFactory_EnsureInitialized()

        return (*GameAdStateFactory_Instance_Access())
}


func (this *GameAdStateFactory) GetCurrentInstance() *GameAdState {
        return this.GameAdState
}


// throws Exception
func (this *GameAdStateFactory) GetInstanceForApp(softwareInformation *SoftwareInformation) IGameAdStateBase {
        this.GameAdState = this.GameAdStateArray[0]
        return this.GameAdStateArray[0]
}


func (this *GameAdStateFactory) IsEnabled() bool {
        return false
}

var GameAdStateFactory_classInit JavaClassInit
func GameAdStateFactory_EnsureInitialized() {
GameAdStateFactory_classInit.Ensure(func() {
GameAdStateFactory_Instance = NewGameAdStateFactory()
})
}
func GameAdStateFactory_Instance_Access() **GameAdStateFactory { GameAdStateFactory_EnsureInitialized(); return &GameAdStateFactory_Instance }
