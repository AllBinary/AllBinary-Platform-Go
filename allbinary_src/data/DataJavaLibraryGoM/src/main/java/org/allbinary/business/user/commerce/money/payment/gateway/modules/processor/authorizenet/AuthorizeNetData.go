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

type AuthorizeNetData struct {
}

var AuthorizeNetData_X_LOGIN string = "x_login"
var AuthorizeNetData_X_TRAN_KEY string = "x_tran_key"
var AuthorizeNetData_X_VERSION string = "x_version"
var AuthorizeNetData_X_TEST_REQUEST string = "x_test_request"
var AuthorizeNetData_X_RELAY_RESPONSE string = "x_relay_response"
var AuthorizeNetData_X_DUPLICATE_WINDOW string = "x_duplicate_window"
var AuthorizeNetData_X_FIRST_NAME string = "x_first_name"
var AuthorizeNetData_X_LAST_NAME string = "x_last_name"
var AuthorizeNetData_X_COMPANY string = "x_company"
var AuthorizeNetData_X_ADDRESS string = "x_address"
var AuthorizeNetData_X_CITY string = "x_city"
var AuthorizeNetData_X_STATE string = "x_state"
var AuthorizeNetData_X_ZIP string = "x_zip"
var AuthorizeNetData_X_COUNTRY string = "x_country"
var AuthorizeNetData_X_PHONE string = "x_phone"
var AuthorizeNetData_X_FAX string = "x_fax"
var AuthorizeNetData_X_CUST_ID string = "x_cust_id"
var AuthorizeNetData_X_CUSTOMER_IP string = "x_customer_ip"
var AuthorizeNetData_X_CUSTOMER_TAX_ID string = "x_customer_tax_id"
var AuthorizeNetData_X_EMAIL_CUSTOMER string = "x_email_customer"
var AuthorizeNetData_X_EMAIL string = "x_email"
var AuthorizeNetData_X_EMAIL_MERCHANT string = "x_email_merchant"
var AuthorizeNetData_X_INVOICE_NUM string = "x_invoice_num"
var AuthorizeNetData_X_DESCRIPTION string = "x_description"
var AuthorizeNetData_X_SHIP_TO_FIRST_NAME string = "x_ship_to_first_name"
var AuthorizeNetData_X_SHIP_TO_LAST_NAME string = "x_ship_to_last_name"
var AuthorizeNetData_X_SHIP_TO_COMPANY string = "x_ship_to_company"
var AuthorizeNetData_X_SHIP_TO_ADDRESS string = "x_ship_to_address"
var AuthorizeNetData_X_SHIP_TO_CITY string = "x_ship_to_city"
var AuthorizeNetData_X_SHIP_TO_STATE string = "x_ship_to_state"
var AuthorizeNetData_X_SHIP_TO_ZIP string = "x_ship_to_zip"
var AuthorizeNetData_X_SHIP_TO_COUNTRY string = "x_ship_to_country"
var AuthorizeNetData_X_AMOUNT string = "x_amount"
var AuthorizeNetData_X_CURRENCY_CODE string = "x_currency_code"
var AuthorizeNetData_X_METHOD string = "x_method"
var AuthorizeNetData_X_TYPE string = "x_type"
var AuthorizeNetData_X_RECURRING_BILLING string = "x_recurring_billing"
var AuthorizeNetData_X_BANK_ABA_CODE string = "x_bank_aba_code"
var AuthorizeNetData_X_BANK_ACCT_NUM string = "x_bank_acct_num"
var AuthorizeNetData_X_BANK_ACCT_TYPE string = "x_bank_acct_type"
var AuthorizeNetData_X_BANK_NAME string = "x_bank_name"
var AuthorizeNetData_X_BANK_ACCT_NAME string = "x_bank_acct_name"
var AuthorizeNetData_X_ECHECK_TYPE string = "x_echeck_type"
var AuthorizeNetData_X_CARD_NUM string = "x_card_num"
var AuthorizeNetData_X_EXP_DATE string = "x_exp_date"
var AuthorizeNetData_X_CARD_CODE string = "x_card_code"
var AuthorizeNetData_X_TRANS_ID string = "x_trans_id"
var AuthorizeNetData_X_AUTH_CODE string = "x_auth_code"
var AuthorizeNetData_X_PO_NUM string = "x_po_num"
var AuthorizeNetData_X_TAX string = "x_tax"
var AuthorizeNetData_X_TAX_EXEMPT string = "x_tax_exempt"
var AuthorizeNetData_X_FREIGHT string = "x_freight"
var AuthorizeNetData_X_DUTY string = "x_duty"


func NewAuthorizeNetData() *AuthorizeNetData {
    this := &AuthorizeNetData{}
    return this
}

