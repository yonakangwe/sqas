# SQAS

## frontend: 4621

## backend: 4622

## list icon <i class="fa-regular fa-rectangle-list text-primary"></i>

## create icon <i class="fa-regular fa-square-plus text-primary"></i>

## edit icon <i class="fa-regular fa-pen-to-square text-primary"></i>

## show icon <i class="fa-regular fa-eye text-primary"></i>

# Colors

These are the colors to be used.
Green: #18AA2C
Blue: #1E2C87
Yellow: #FACA15
Red: #CD0022
Black: #000000

# SSV Design

When creating ssv -> use standard team formulation and assessment creation

Then, use the obtained assesment_id from above and fill in these data:

## ssv_assessment - Rachel

- id
- assessment_id
- ssv_type_id
- initiator_id
- initiator_name
- incident_date
- iccident_reported_date
- incident_description
- main_objective

## ssv_tor - Nixson

- id
- assessment_id
- tor
- meta_info

## ssv_methodology - Nixson

- id
- assessment_id
- methodology
- meta_info

## ssv_initiator (Minister (MoEST), Permanent Secretary (MoEST), Education Commissioner, DSQA,RAS, DAS, DEO, REO, DEO, DC, RC, Member of Perliament, Parents, Community, Others) - warda

- id
- position
- meta_info

## ssv_type (allegations, complains, others) - warda

- id
- name
- description
- meta_info

Report generated should have the following: (reuse -> report_assessment)

- Introduction,
- Vist objectives,
- Main findings,
- Recommendations,
- Linked domain(s) -> this should be stored in the assessment_domain table
- Attachment

## ssv_report - nixson

- id
- ssv_assessment_id
- introduction
- objectives
- main_findings
- recommendations
- attachment Reporting Mechanism
- Team leader writes a report after completing the SSV.
- Upon submission, the report should only be viewed by DSQA.
- DSQA can select who can view the report and assign the given SQA officer for review and recommendations.
- SQA Officer create a short summary of key findings and submit

NOTIFICATION TYPES

- sse hos endorsement - from cp
- sse weo endorsement - from hos
- sse d1 endorsement - from weo
- visit notification - from team leader
- sse verification - from team leader
- work plan - from team leader
- wsv endorsement (endorsed, report card, wsv report, school response if present)
- fsv endorsement
- weo verification -> WEO
- report assignment
- report completion
- report submission
- report verification
- report access

COMMENT TYPES

- assessment
- report

SSE -> HOS -> notification, nixon
SSE -> WEO -> notification, warda -> notify WEO on HOS signing
SSE -> DI -> notification, warda -> notify D1 on WEO endorsement

Visit Notification -> HOS ,nixon -> notify HOS

WORK PLAN -> notify -> grace

SSE verification by SQAO on rejection -> notification,comments ->notify HOS,Chairparetion

nixon -> nofity WSV & FSV endorsement (initiator)(notification,comments)

nixon -> notify HOS,WEO,Chairperson(notification + comments), on WSV & FSV endorsement & Report Card generation & WSV report if actionable send notification + comment

nixon -> on school reponse -> notification to WEO

nixon -> on WEO verification(school reponse) notify HOS,initiator,Team leader

Consolidated report -> on assign officer send (notification,comment)

assign officer -> on submit (notification,comment)

assign officer -> on approved notify assign officer (notification,comment)

assign officer -> on denied notify assign officer (notification,comment)

on submit notify next office

nixon -> SSV on grant report access notify to those given access

nixon -> On creating report initiator + DSQA notify

Incoming

- Proof read,
- Accepted
- Rejected

nmaist2024Xke45602

346108

assessment evaluation step

SSV

A Secured Mobile-Based Application Approach for Efficient Birth and Death Registration via SMS with Data Analysis in Rural Areas

1.An Email to notify HOS about actionable required - Warda Add Email Template
2.An Email to notify WEO for review of actionable required - Warda Add Email Template
3.While Creating team (Regional/Council SQAO do not appear Only HQ) - Warda Check How SQAO are retrieved
(NOTE: SQA officer should appear based on geographical level where assessment is initiated)

4.Some Users have no Assessment Tab, On left Navbar - Warda Add this link to those users
5.FSV preview on assessment domain - collapse - Warda Check the HTML template
6.List of schools returns duplicate data - Nixon check the QUERY
7.On click Conduct SSV for the first time returns error- check for nil issue - Warda
8.Submit of SSV return black page - Check redirection link - Nixon Check the link
9.HOS was not able to see list of assessment of actionable - Warda Check on this(Some commits might have affected this)

Todays Online Meeting

1. Dashboard Review
2. Report Asssement
3. Report Progress
4. SSV - SSV should only be seen and preview on completion to only having access

################

IP: 41.59.229.25
Domain: sqas.moe.got.tz
SQAS : https://sqas.test.moe.go.tz
Username: moest01
Password: nywila_321

ssh -p 1022 moest01@41.59.229.25
################



# Improvements
1. Filter option for subjects on Create New Subject
2. (on study leave on select study list university.(TZ), or internation or others)
3. On selection of sponsor, add filled to provide descriptions
4. Language switch
5. Comment is not seen on return SSE/Email not received
6. System does not allow changes to be made after Rollback is iniated
5. Submit/Approve button should have a confirmation(YES/NO)
7. Visit notification
8. Label Description

These are the colors to be used in HANDBOOK.
#0f7e56 - GREEN
#dcdbd5 - Gray

#343a40

# sqas
