# Battery to Plan evaluator for Energy Made Easy data
This repository hosts a program to evaluate your meter data in nem12 format against the plans that Energy Made Easy hosts so you can evaluate what different sizes of batteries and reserve/contribution caps could cost you.

Information about the data that Energy Made Easy provides is available here https://www.aer.gov.au/energy-product-reference-data

## Key Features

- Store all information in an SQLite database
- Load nem12 import/export meter data
- Load production consumption data from csv file
- Load plans from Energy Made Easy for specified retailers
- Load plan details from Energy Made Easy for specified post code
- Evaluate plans with parameters to control
  - Battery size
  - Reserved battery percent
  - Topup from grid
  - Contribute to grid down to battery percentage
  - Contribute to grid based on yesterday's usage

## Usage

There is not a compiled version of this program released.  You need to download the source code, and run it interactively with Go.  
The go language interpreter and compiler can be downloaded from https://go.dev/doc/install  
This repository can be cloned as per the instructions here: https://docs.github.com/en/repositories/creating-and-managing-repositories/cloning-a-repository  

Once you have the repository cloned, open a terminal session and navigate to where you downloaded the repository to.  
```
go run main.go --help
```

## Setting up to use

To use, you will need to request your nem12 formatted meter data from your energy provider.  The process for this varies depending on who your energy provider is.  
Or you will need to access your consumption data if you already have load monitoring in place from a solar installation.  
If you are going to use consumption data then it needs to be formatted as follows:  
Header row with the column labels.  These are ignored by the program, but it automatically skips the 1st record.  
Data records in intervals of 5 minutes, 15 minutes or 30 minutes.  
Values are in Wh, so a value of 203 is 0.203kWh.  
It should look like this, and yes that is American date format as that is what my system produces.  
```
Date Time,Energy Produced,Energy Consumed,Exported To Grid, Imported From Grid
06/20/2023 00:00,0,203,0,203
06/20/2023 00:30,0,174,0,174
06/20/2023 01:00,0,200,0,200
06/20/2023 01:30,0,215,0,215
06/20/2023 02:00,0,137,0,137
06/20/2023 02:30,0,118,0,118
06/20/2023 03:00,0,113,0,113
06/20/2023 03:30,0,106,0,106
06/20/2023 04:00,0,118,0,118
06/20/2023 04:30,0,128,0,128
06/20/2023 05:00,0,131,0,131
06/20/2023 05:30,0,125,0,125
06/20/2023 06:00,0,148,0,148
06/20/2023 06:30,9,185,0,176
06/20/2023 07:00,52,160,0,108
06/20/2023 07:30,425,412,13,0
06/20/2023 08:00,1381,575,806,0
```

## Initial energy load

The initial load consists of loading your nem12 or consumption data into the database, and rolling them up for use.  
This only needs to be done once, unless you have new data that you want to analyse.  

### Loading energy data

There are two similar commands to load your data.  Choose the one based on nem or consumption depending on the data you have.  
```databasefile.db``` is the name and location of the database file that will be used.  If it doesn't exist, it will be created.  
```filename.csv``` is the name and location of the nem or consumption file that you want to load.  
```--replace``` instructs the program to replace the existing usage data in the database.  

```
go run main.go --database databasefile.db load consumption --input filename.csv --replace
go run main.go --database databasefile.db load nem --input filename.csv --replace
```
There is help available by adding ```--help``` on the command line.  

An example showing some of the output from loading a nem12 file:  
```
go run main.go --database example.db load nem --input nem12.file.csv
time="2026-07-17 21:13:04" level=info msg="loadnem12file: Logging initiated with level info"
time="2026-07-17 21:13:04" level=info msg="loadnem12file: Date 2024-06-25 00:00:00 +0000 UTC for Row 2"
time="2026-07-17 21:13:04" level=info msg="loadnem12file: Date 2024-06-26 00:00:00 +0000 UTC for Row 3"
time="2026-07-17 21:13:04" level=info msg="loadnem12file: Date 2024-06-27 00:00:00 +0000 UTC for Row 4"
time="2026-07-17 21:13:04" level=info msg="loadnem12file: Date 2024-06-28 00:00:00 +0000 UTC for Row 5"
time="2026-07-17 21:13:04" level=info msg="loadnem12file: 400 received.  Ignoring..."
time="2026-07-17 21:13:04" level=info msg="loadnem12file: 400 received.  Ignoring..."
time="2026-07-17 21:13:04" level=info msg="loadnem12file: 400 received.  Ignoring..."
time="2026-07-17 21:13:04" level=info msg="loadnem12file: Date 2024-06-29 00:00:00 +0000 UTC for Row 9"
time="2026-07-17 21:13:04" level=info msg="loadnem12file: Date 2024-06-30 00:00:00 +0000 UTC for Row 10"
time="2026-07-17 21:13:04" level=info msg="loadnem12file: Date 2024-07-01 00:00:00 +0000 UTC for Row 11"
.......
time="2026-07-17 21:13:18" level=info msg="loadnem12file: Date 2026-06-21 00:00:00 +0000 UTC for Row 1578"
time="2026-07-17 21:13:18" level=info msg="loadnem12file: Date 2026-06-22 00:00:00 +0000 UTC for Row 1579"
time="2026-07-17 21:13:18" level=info msg="loadnem12file: Date 2026-06-23 00:00:00 +0000 UTC for Row 1580"
time="2026-07-17 21:13:18" level=info msg="loadnem12file: 900 received."
time="2026-07-17 21:13:18" level=info msg="loadnem12file: upserted 419904 records to database"
```

### Rolling your data up

Energy use for plans is charged based on the amount of kWh that are utilised in an hourly block.  The Rollup process takes the data loaded from the nem12 or consumption file and rolls it up to 24 records per day.  It also calculates the demand values for each hourly block.  

```
go run main.go --database example.db analyse rollup
time="2026-07-17 21:18:28" level=info msg="rolluprawmeterdata: logging initiated with level info"
time="2026-07-17 21:18:28" level=info msg="rolluprawmeterdata: removed 0 records prior to rollup"
time="2026-07-17 21:18:28" level=info msg="rolluprawmeterdata: removed 0 records prior to rollup"
time="2026-07-17 21:18:29" level=info msg="rolluprawmeterdata: rolled 209952 records to 8760 hourly records and 168 weekday records"
```

## Loading plan data

Loading the plan data should be done when you want to do a new set of analysis.  Don't rely on the data that you loaded last time, as the energy retailers add new plans on a fairly regular basis, and do change existing plans.  

### Getting plan data

To get the plan data, you do need to know which retailers you want plans from.  Choosing which ones can be as "simple" as using Energy Made Easy for an initial assessment of the cheaper retailers in your area, or getting a list of all of them.  
Sadly there is not a data source other than a PDF of the retailer name to Consumer Data Right Brand, which is needed for this program to work.  As such you will need to review the PDF here https://www.aer.gov.au/documents/consumer-data-right-energy-retailer-base-uris-and-cdr-brands which has the mapping from the retailer name to the CDR Brand.  
The following example shows the command to get the plans from Radian Energy, chosen at random from the list.   
```
go run main.go --database example.db get plans --provider radian
time="2026-07-17 20:27:19" level=info msg="loadplansweb: Logging initiated with level info"
time="2026-07-17 20:27:19" level=info msg="loadplansweb: fetching plans for provider radian"
time="2026-07-17 20:27:20" level=info msg="loadplansweb: meta total records 19 and processed 19 records"
```

If you are refreshing existing plan data, then you can leave the --provider flag off, and all retailers loaded in the past will be refreshed.  

```
go run main.go --database example.db get plans
time="2026-07-17 21:22:06" level=info msg="loadplansweb: Logging initiated with level info"
time="2026-07-17 21:22:06" level=info msg="loadplansweb: fetching plans for provider radian"
time="2026-07-17 21:22:07" level=info msg="loadplansweb: meta total records 19 and processed 19 records"
```

### Getting plan detail data

The plan detail data contains the rates and other features about the plans.  You need this to be able to calcuate the costs for energy.  
You can request either by retailer, or by postcode.  
The following example shows the command to get all plans for the postcode 5000.  This was chosen because it is a postcode that Radian Energy supports.  
```
go run main.go --database example.db get plan --postcode 5000
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: Logging initiated with level info"
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: fetching plan details for provider radian"
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: has found 8 plans for radian"
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: loading IOR1009968MRE1@EME Sustainable Home: RESELE"
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: loading IOR1009977MRE1@EME Basic Home: RSRCL"
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: loading IOR1009959MRE1@EME Sustainable Home: RTOUCL"
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: loading IOR1009976MRE1@EME Sustainable Home: RSR"
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: loading IOR1009960MRE1@EME Sustainable Home: RTOU"
time="2026-07-17 21:09:20" level=info msg="loadplandetailweb: loading IOR1009962MRE1@EME Sustainable Home: RSRCL"
time="2026-07-17 21:09:21" level=info msg="loadplandetailweb: loading IOR1009969MRE1@EME Basic Home: RSR"
time="2026-07-17 21:09:21" level=info msg="loadplandetailweb: loading IOR1009961MRE1@EME Sustainable Home: RESELECL"
```

If you are refreshing existing plan detail data, then just rerun the same command as before.  You should refresh at the plans level, before refreshing the plan details.  

```
go run main.go --database example.db get plan --postcode 5000
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: Logging initiated with level info"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: fetching plan details for provider radian"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: has found 8 plans for radian"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: loading IOR1009968MRE1@EME Sustainable Home: RESELE"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: loading IOR1009977MRE1@EME Basic Home: RSRCL"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: loading IOR1009959MRE1@EME Sustainable Home: RTOUCL"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: loading IOR1009976MRE1@EME Sustainable Home: RSR"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: loading IOR1009960MRE1@EME Sustainable Home: RTOU"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: loading IOR1009962MRE1@EME Sustainable Home: RSRCL"
time="2026-07-17 21:24:14" level=info msg="loadplandetailweb: loading IOR1009969MRE1@EME Basic Home: RSR"
time="2026-07-17 21:24:15" level=info msg="loadplandetailweb: loading IOR1009961MRE1@EME Sustainable Home: RESELECL"
```

## Calculating the cost against your data

There are 2 modes of operation provided.  
- ```plancost```, which calculates how much the plan will cost without batteries.
- ```batterycost```, which calculates how much the plan will cost with batteries.

### Plan cost analysis

Plan cost analysis uses the hourly data to calculate how much each day will cost and sums the result up and saves it in the database.  
You can filter the plans chosen for analysis based on the following flags:
- ```--cl``` add to include controlled load plans.  **Controlled Load costing is not implemented**
- ```--demand``` add to include demand plans.
- ```--single``` add to include single rate plans.
- ```--business``` add to switch from residential plans to business plans

Execute the command as follows:  
```
go run main.go --database example.db analyse plancost --postcode 5000
time="2026-07-17 21:31:14" level=info msg="calcplancost: logging initiated with level info"
time="2026-07-17 21:31:14" level=info msg="calcplancost: using start date of 2025-06-23 23:59:59 +0000 UTC and end date of 2026-06-23 00:00:00 +0000 UTC found 8760 records"
time="2026-07-17 21:31:14" level=info msg="getPlans: type RESIDENTIAL, postcode 5000, plan , cl false, demand false, sr false, dist "
time="2026-07-17 21:31:14" level=info msg="calcplancost: has found 2 plans for 5000"
time="2026-07-17 21:31:14" level=info msg="calcplancost: costed 2 plans"
```

### Battery cost analysis

Battery cost analysis uses the hourly data, combined with the size of the battery and reserve numbers to calculate how much each day will cost, allowing for charging the battery from solar, if you have export/production numbers, or charging from the grid, if the cost is less than the export to the grid price.  
Battery cost analysis can not determine solar production from a system that is not included in the nem12 or consumption data.  

You can filter the plans chosen using the same flags as above, with the additional following flags:
- ```--batcap 10``` allows setting the capacity of the battery in kWh
- ```--batres 20``` allows setting the reserved capacity of the battery in %.  The program will not allow the battery to be discharged below this level.  
- ```--batgrid``` add to allow the battery to be charged from the grid
- ```--fc 85``` allows setting the reserved capacity of the battery in % when discharging to the grid. (fc overides pc)
- ```--pc 15``` allows setting the predictive capacity of the battery based on yesterdays load plus the percentage listed.

The pc option is intended to simulate a batteries AI capability to discharge to the grid.  It should be much less capable compared to what a reasonable AI system that takes into account your historic usage and the predicted weather would do.  Your milage will vary!  

Example of a 21 kWh battery, keeping 5% reserved, and contributing down to 45% charge to the grid, and allowing charge from the grid.

```
go run main.go --database example.db analyse batterycost --postcode 5000 --batcap 21 --batres 5 --batgrid --fc 45
time="2026-07-17 21:50:23" level=info msg="modelplancost: logging initiated with level info"
time="2026-07-17 21:50:23" level=info msg="modelplancost: using start date of 2025-06-23 23:59:59 +0000 UTC and end date of 2026-06-23 00:00:00 +0000 UTC found 8760 records"
time="2026-07-17 21:50:23" level=info msg="getPlans: type RESIDENTIAL, postcode 5000, plan , cl false, demand false, sr false, dist "
time="2026-07-17 21:50:23" level=info msg="modelplancost: has found 2 plans for 5000"
time="2026-07-17 21:50:24" level=info msg="modelplancost: costed 2 plans"
```

You may see information messages like the following, which indicates that the lowest price for electricity exceeds the maximum price for contributing to the grid.  
```
time="2026-07-17 22:31:01" level=info msg="modelplancost: plan ORI1133820MRE1@EME does not allow battery export as it is price prohibitive"
```
This indicates that the analysis of this plan will not contribute from the battery into the grid.  


## Getting the reports

At this stage the reports are all console reports.  
You may want to pipe this output to a file of your terminal window doesn't allow scrolling.  

### Runs Report

This report shows all the analysis runs that have been made.  The report shows the options provided on the command line.  
You need the ID number to request detailed reports.  

```
go run main.go --database example.db report runs
time="2026-07-17 21:52:46" level=info msg="reportruns: logging initiated with level info"
┌───┬────────────────────────────────────────┬───────────────┬────────┬────────┬────┬──────────┬───────┬───────┬───────────┬────────┬───────┬───────┬────────┬────────┬──────┬──────┬───────┬────────────┬────────────┐
│ID │ANALYSIS                                │TYPE           │POSTCODE│BUSINESS│PLAN│CONTROLLED│DEMAND │SINGLE │DISTRIBUTOR│BATTERY │BATTERY│BATTERY│BATTERY │BATTERY │MAX   │MAX   │FIXED  │FIXED       │DYNAMIC     │
│   │DATE                                    │               │        │        │    │LOAD      │       │RATE   │           │CAPACITY│RESERVE│GRID   │CHARGE  │DISHARGE│GRID  │GRID  │OR     │CONTRIBUTION│CONTRIBUTION│
│   │TIME                                    │               │        │        │    │          │       │       │           │        │       │       │EFFIENCY│EFFIENCY│DRAW  │EXPORT│DYNAMIC│PERCENT     │            │
├───┼────────────────────────────────────────┼───────────────┼────────┼────────┼────┼──────────┼───────┼───────┼───────────┼────────┼───────┼───────┼────────┼────────┼──────┼──────┼───────┼────────────┼────────────┤
│ 1 │ 2026-07-17 21:31:14.7393029 +1000 AEST │ CalcPlanCost  │ 5000   │ false  │    │ false    │ false │ false │           │ 0      │ 0     │ false │ 0      │ 0      │ 0    │ 0    │ false │ 0          │ 0          │
│ 2 │ 2026-07-17 21:50:23.9701765 +1000 AEST │ ModelPlanCost │ 5000   │ false  │    │ false    │ false │ false │           │ 21     │ 5     │ true  │ 90     │ 95     │ 9500 │ 5000 │ true  │ 45         │ -1         │
└───┴────────────────────────────────────────┴───────────────┴────────┴────────┴────┴──────────┴───────┴───────┴───────────┴────────┴───────┴───────┴────────┴────────┴──────┴──────┴───────┴────────────┴────────────┘
```

### Detail Report

This report shows you the cost for each plan that was analysed in a run.  And the URL to allow you to view the plan details on Energy Made Easy.  
It does allow sorting of the results by the fields that have been coded.  Use the flag ```--orderby``` followed by the field name:
- TotalCostIE <-- sort ascending by the total cost from Import/Export data
- TotalCostCP <-- sort ascending by the total cost from Consumption/Production data

The following example shows the output from the Calc Plan Cost report 1 above.
```
go run main.go --database example.db report run 1
time="2026-07-17 22:00:24" level=info msg="reportrun: logging initiated with level info"
┌────────────┬────────────────────┬──────────────────────────┬────────┬────────┬─────────┬─────────┬─────────┬─────────┬────────┬─────────┬─────────────────────────────────────────────┬────────────────────────────────────────────────────────────────────────┐
│ BRAND NAME │      PLAN ID       │        PLAN NAME         │ DAILY  │ DEMAND │  TOTAL  │ IMPORT  │  SOLAR  │  TOTAL  │ IMPORT │  SOLAR  │       DISCOUNTS INCENTIVES ELIGIBILTY       │                                PLAN URL                                │
│            │                    │                          │ CHARGE │ CHARGE │ COST IE │ CHARGE  │ FEED IN │ COST CP │ CHARGE │ FEED IN │                                             │                                                                        │
│            │                    │                          │        │        │         │   IE    │   IE    │         │   CP   │   CP    │                                             │                                                                        │
├────────────┼────────────────────┼──────────────────────────┼────────┼────────┼─────────┼─────────┼─────────┼─────────┼────────┼─────────┼─────────────────────────────────────────────┼────────────────────────────────────────────────────────────────────────┤
│ iO Energy  │ IOR1009960MRE1@EME │ Sustainable Home: RTOU   │ 602.25 │ 0      │ 2403.1  │ 1797.21 │ -3.64   │ 0       │ 0      │ 0       │ Eligibilty:-                                │ https://www.energymadeeasy.gov.au/plan?postcode=5000&id=IOR1009960MRE1 │
│            │                    │                          │        │        │         │         │         │         │        │         │ OTHER [You must commence on email billing.↩ │                                                                        │
│            │                    │                          │        │        │         │         │         │         │        │         │  You may change this later at any time] (e↩ │                                                                        │
│            │                    │                          │        │        │         │         │         │         │        │         │ -Billing)                                   │                                                                        │
│ iO Energy  │ IOR1009968MRE1@EME │ Sustainable Home: RESELE │ 602.25 │ 0      │ 2431.72 │ 1825.83 │ -3.64   │ 0       │ 0      │ 0       │ Eligibilty:-                                │ https://www.energymadeeasy.gov.au/plan?postcode=5000&id=IOR1009968MRE1 │
│            │                    │                          │        │        │         │         │         │         │        │         │ OTHER [You must commence on email billing.↩ │                                                                        │
│            │                    │                          │        │        │         │         │         │         │        │         │  You may change this later at any time] (e↩ │                                                                        │
│            │                    │                          │        │        │         │         │         │         │        │         │ -Billing)                                   │                                                                        │
└────────────┴────────────────────┴──────────────────────────┴────────┴────────┴─────────┴─────────┴─────────┴─────────┴────────┴─────────┴─────────────────────────────────────────────┴────────────────────────────────────────────────────────────────────────┘
```

The following example shows the output from the Model Plan Cost report 2 above.
```
go run main.go --database example.db report run 2
time="2026-07-17 22:02:29" level=info msg="reportrun: logging initiated with level info"
┌────────────┬────────────────────┬──────────────────────────┬────────┬────────┬─────────┬────────┬─────────┬─────────┬────────┬─────────┬─────────────────────────────────────────────┬────────────────────────────────────────────────────────────────────────┐
│ BRAND NAME │      PLAN ID       │        PLAN NAME         │ DAILY  │ DEMAND │  TOTAL  │ IMPORT │  SOLAR  │  TOTAL  │ IMPORT │  SOLAR  │       DISCOUNTS INCENTIVES ELIGIBILTY       │                                PLAN URL                                │
│            │                    │                          │ CHARGE │ CHARGE │ COST IE │ CHARGE │ FEED IN │ COST CP │ CHARGE │ FEED IN │                                             │                                                                        │
│            │                    │                          │        │        │         │   IE   │   IE    │         │   CP   │   CP    │                                             │                                                                        │
├────────────┼────────────────────┼──────────────────────────┼────────┼────────┼─────────┼────────┼─────────┼─────────┼────────┼─────────┼─────────────────────────────────────────────┼────────────────────────────────────────────────────────────────────────┤
│ iO Energy  │ IOR1009968MRE1@EME │ Sustainable Home: RESELE │ 602.25 │ 0      │ 139.1   │ 457.32 │ 920.47  │ 0       │ 0      │ 0       │ Eligibilty:-                                │ https://www.energymadeeasy.gov.au/plan?postcode=5000&id=IOR1009968MRE1 │
│            │                    │                          │        │        │         │        │         │         │        │         │ OTHER [You must commence on email billing.↩ │                                                                        │
│            │                    │                          │        │        │         │        │         │         │        │         │  You may change this later at any time] (e↩ │                                                                        │
│            │                    │                          │        │        │         │        │         │         │        │         │ -Billing)                                   │                                                                        │
│ iO Energy  │ IOR1009960MRE1@EME │ Sustainable Home: RTOU   │ 602.25 │ 0      │ 261.34  │ 569.13 │ 910.04  │ 0       │ 0      │ 0       │ Eligibilty:-                                │ https://www.energymadeeasy.gov.au/plan?postcode=5000&id=IOR1009960MRE1 │
│            │                    │                          │        │        │         │        │         │         │        │         │ OTHER [You must commence on email billing.↩ │                                                                        │
│            │                    │                          │        │        │         │        │         │         │        │         │  You may change this later at any time] (e↩ │                                                                        │
│            │                    │                          │        │        │         │        │         │         │        │         │ -Billing)                                   │                                                                        │
└────────────┴────────────────────┴──────────────────────────┴────────┴────────┴─────────┴────────┴─────────┴─────────┴────────┴─────────┴─────────────────────────────────────────────┴────────────────────────────────────────────────────────────────────────┘
```

From these two reports you can see that the battery system has the potential to save over $2000 for this plan combination.  You can also see from the 1st report that the energy that was exported to the grid between 10am and 4pm cost the customer money.  This shows that the retailer has provided the timings around the solar exports correctly.  
Please note that the Sustainable Home: RESELE plan had a 2c Charge between 10am and 3:59pm for solar contributions, a 30c Rebate between 6pm and 8:59pm and a 4c Rebate at all other times.  The program takes that into account, and chooses to discharge the battery between 6pm and 8:59pm, whilst it would have attempted to soak up any excess solar generation to recharge the battery.  As this plan had a 10c rate between 10am and 2:59pm, and the flags allowed, it would have charged from the grid as well.  

The program will not charge from the grid if the power is more expensive than what you can get when exporting.  

### Top n Report

This report returns the top n plans for each brand across the set of runs that you ask for.  
For each run that you want to include in the report add an additional ```--run nn```.  

The following example shows the start of a top 5 report for runs 11 and 12.  The runs in question were for a 21kWh battery, with changes to the battery reserved amount.  

```
go run main.go --database example.db report top 5 --run 11 --run 12
time="2026-07-17 23:57:17" level=info msg="reportrun: logging initiated with level info"
┌───────────────┬────────────────────┬──────────────────────────────────────────────┬────────┬────────┬─────────┬────────┬─────────┬─────────┬────────┬─────────┬─────────┬──────────┬─────────────┬─────────┬─────────┬─────────────────────────────────────────────┬───────────────────────────────────────────────────────────────────────┐
│  BRAND NAME   │      PLAN ID       │                  PLAN NAME                   │ DAILY  │ DEMAND │  TOTAL  │ IMPORT │  SOLAR  │  TOTAL  │ IMPORT │  SOLAR  │ BATTERY │ BATTERY  │   BATTERY   │  DAYS   │  DAYS   │       DISCOUNTS INCENTIVES ELIGIBILTY       │                               PLAN URL                                │
│               │                    │                                              │ CHARGE │ CHARGE │ COST IE │ CHARGE │ FEED IN │ COST CP │ CHARGE │ FEED IN │  SIZE   │ RESERVED │ CONTRIBUTED │  WITH   │  WITH   │                                             │                                                                       │
│               │                    │                                              │        │        │         │   IE   │   IE    │         │   CP   │   CP    │         │          │             │ IMPORT  │ IMPORT  │                                             │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │ COST IE │ COST CP │                                             │                                                                       │
├───────────────┼────────────────────┼──────────────────────────────────────────────┼────────┼────────┼─────────┼────────┼─────────┼─────────┼────────┼─────────┼─────────┼──────────┼─────────────┼─────────┼─────────┼─────────────────────────────────────────────┼───────────────────────────────────────────────────────────────────────┤
│ iO Energy     │ IOR1009968MRE1@EME │ Sustainable Home: RESELE                     │ 602.25 │ 0      │ 139.1   │ 457.32 │ 920.47  │ 0       │ 0      │ 0       │ 21      │ 1.05     │ 9.45        │ 364     │ 0       │ Eligibilty:-                                │ https://www.energymadeeasy.gov.au/plan?postcode=5000&id=IOR1009968MRE │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ OTHER [You must commence on email billing.↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │  You may change this later at any time] (e↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ -Billing)                                   │                                                                       │
│ AGL           │ AGL1067318MRE2@EME │ Three for Free (No Exit Fee)                 │ 657.09 │ 0      │ 202.55  │ 83.88  │ 538.43  │ 0       │ 0      │ 0       │ 21      │ 1.05     │ 9.45        │ 84      │ 0       │ Incentives:-                                │ https://www.energymadeeasy.gov.au/plan?postcode=5000&id=AGL1067318MRE │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ Three for Free Usage [Free electricity usa↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ ge applies from 10am to 1pm every day. Dai↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ ly supply charges still apply. This rate c↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ an change with notice to you.]              │                                                                       │
│ AGL           │ AGL1067319MRE2@EME │ Three for Free - New to AGL (No Exit Fee)    │ 657.09 │ 0      │ 202.55  │ 83.88  │ 538.43  │ 0       │ 0      │ 0       │ 21      │ 1.05     │ 9.45        │ 84      │ 0       │ Incentives:-                                │ https://www.energymadeeasy.gov.au/plan?postcode=5000&id=AGL1067319MRE │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ Three for Free Usage [Free electricity usa↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ ge applies from 10am to 1pm every day. Dai↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ ly supply charges still apply. This rate c↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ an change with notice to you.]              │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ $150 sign up credit [For new & moving AGL ↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ customers who stay with AGL at the same ad↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ dress for 90 days from start of the plan. ↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ Credit will appear on next bill after 90 d↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ ays. Non-transferable. Accounts may be exc↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ luded from receiving more than one credit ↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ per fuel in 12 months]                      │                                                                       │
│ iO Energy     │ IOR1009968MRE1@EME │ Sustainable Home: RESELE                     │ 602.25 │ 0      │ 251.73  │ 568.35 │ 918.87  │ 0       │ 0      │ 0       │ 21      │ 4.2      │ 9.45        │ 364     │ 0       │ Eligibilty:-                                │ https://www.energymadeeasy.gov.au/plan?postcode=5000&id=IOR1009968MRE │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ OTHER [You must commence on email billing.↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │  You may change this later at any time] (e↩ │                                                                       │
│               │                    │                                              │        │        │         │        │         │         │        │         │         │          │             │         │         │ -Billing)                                   │                                                                       │
```

## Known Issues

The data from Energy Made Easy is only as good as that provided by the retailers.  Although the data model allows a retailer to state that they will pay you 34 cents per kWh that you generate between 7pm and 8:59pm with a cap of 15 kWh, and then reduce the rate paid to 5 cents per kWh uncapped, not all retailers will enter the data correctly.

The data model allows the retailers to put text comments about Discounts, Incentives and Eligibilty.  This program does NOT take that into account.  

Some retailers have a decimal point in the volume field of single rates, which this program doesn't currently handle.  