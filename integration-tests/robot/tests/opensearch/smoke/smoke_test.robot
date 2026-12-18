*** Variables ***
${SMOKE_TEST_INDEX_NAME}  smoke_test
${SLEEP_TIME}             5s

*** Settings ***
Library  String
Resource  ../shared/keywords.robot
Suite Setup  Prepare
Suite Teardown  Delete All Sessions

*** Keywords ***
Prepare
    Prepare OpenSearch

Delete Index And Check Status
    [Arguments]  ${name}
    ${response}=  Delete OpenSearch Index  ${name}
    Should Be Equal As Strings  ${response.status_code}  200

*** Test Cases ***
Create Index
    [Tags]  smoke  index  create_index
    ${response}=  Create OpenSearch Index  ${SMOKE_TEST_INDEX_NAME}
    Should Be Equal As Strings  ${response.status_code}  200

Get Index
    [Tags]  smoke  index  get_index
    ${response}=  Get OpenSearch Index  ${SMOKE_TEST_INDEX_NAME}
    Should Be Equal As Strings  ${response.status_code}  200

Create Document
    [Tags]  smoke  document  create_document
    Set Global Variable  ${name}  John
    Set Global Variable  ${age}  25
    ${document}=  Set Variable  {"age": "${age}", "name": "${name}"}
    Create Document ${document} For Index ${SMOKE_TEST_INDEX_NAME}

Search Document
    [Tags]  smoke  document  search_document
    Sleep  ${SLEEP_TIME}
    ${document}=  Find Document By Field  ${SMOKE_TEST_INDEX_NAME}  name  ${name}
    Should Be Equal As Strings  ${document['age']}  ${age}

Update Document
    [Tags]  smoke  document  update_document
    ${newAge}=  Set Variable  26
    ${document}=  Set Variable  {"age": "${newAge}", "name": "${name}"}
    ${response}=  Update document ${document} For Index ${SMOKE_TEST_INDEX_NAME}
    Should Be Equal As Strings  ${response.status_code}  200
    Sleep  ${SLEEP_TIME}
    ${document}=  Find Document By Field  ${SMOKE_TEST_INDEX_NAME}  name  ${name}
    Should Be Equal As Strings  ${document['age']}  ${newAge}

Delete Document
    [Tags]  smoke  document  delete_document
    Delete Document For Index ${SMOKE_TEST_INDEX_NAME}

Delete Index
    [Tags]  smoke  index  delete_index
    # Deletion can fail if a backup snapshot of the index is in progress
    Wait Until Keyword Succeeds  5x  ${SLEEP_TIME}
    ...  Delete Index And Check Status  ${SMOKE_TEST_INDEX_NAME}
