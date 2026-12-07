![image](img/domonda_logo_schriftzug.png)

# DOMONDA API

The Domonda API is a comprehensive platform for managing financial documents, invoices, and master data. It provides three complementary interfaces:

[**GraphQL**](#graphql-api) is the main API for querying data and changing single data items with mutations. Use this for reading documents, invoices, partners, and other entity data, as well as for making individual changes.

[**REST**](#rest-api) is used for file uploads/downloads and bulk operations. This includes:
- Uploading document PDFs and invoice data
- Downloading document PDFs with audit trails
- Bulk importing master data (partners, GL accounts, bank accounts, real estate objects)
- Retrieving custom document fields

[**MCP**](#mcp-server-ai-assistant-access) lets AI assistants (Claude, ChatGPT, and other MCP-capable agents) read your financial data and upload documents using natural language, over the Model Context Protocol.

[**Authentication**](#authentication) is identical for both GraphQL and REST APIs and uses Bearer token authentication with API keys that provide access to a specific client company's data.

[**Go SDK**](#go-sdk) is available at [github.com/domonda/api/golang/domonda](https://pkg.go.dev/github.com/domonda/api/golang/domonda) for type-safe API interactions with client-side validation.

> **New — AI assistant access (MCP).** You can now connect Claude, ChatGPT, and other AI assistants to your Domonda data through the new [MCP server](#mcp-server-ai-assistant-access): ask questions in plain language, read documents, invoices, and payments, and optionally upload files.

## Table of Contents

1. [**Authentication**](#authentication)
2. [**GraphQL API**](#graphql-api)
   * [Graph*i*QL interactive access and documentation](#graphiql-interactive-access-and-documentation)
   * [Basic GraphQL usage](#basic-graphql-usage)
   * [GraphQL query examples](#graphql-query-examples)
   * [GraphQL mutation examples](#graphql-mutation-examples)
3. [**REST API**](#rest-api)
   * [Document PDF download](#document-pdf-download)
   * [File uploads](#file-uploads)
   * [Upload structured invoice data as JSON](#upload-structured-invoice-data-as-json)
   * [Upload company master data as JSON](#upload-company-master-data-as-json)
   * [Get document's custom fields](#get-documents-custom-fields)
4. [**MCP Server (AI assistant access)**](#mcp-server-ai-assistant-access) — **new**
5. [**Go SDK**](#go-sdk)
   * [Installation](#installation)
   * [Migrating from github.com/ungerik/go-fs](#migrating-from-githubcomungerikgo-fs)
   * [Usage examples](#usage-examples)
   * [Upload iDWELL CRM ticket](#put-idwell-crm-ticket)

## Authentication

Authentication for [GraphQL](#graphql-api) and [REST](#rest-api) requests
is implemented via `Bearer` token that holds an API key specific to a client-company. 

In the following examples, replace `${DOMONDA_API_KEY}` with your actual API key.

```http
POST https://domonda.app/api/public/graphql

Authorization: Bearer ${DOMONDA_API_KEY}
```

Minimal example:

```sh
curl -X POST \
  -H "Authorization: Bearer ${DOMONDA_API_KEY}" \
  -H "Content-Type: application/graphql" \
  --data "{ allDocuments{ totalCount } }" \
  -o - \
  https://domonda.app/api/public/graphql
```

The GraphQL endpoint answers a key it does not accept with
`401 Unauthorized` and an empty body, whatever the reason, for example
a malformed key, an expired or revoked key, or a deleted client-company.
A new API key resolves each of these.


## GraphQL API

### Graph*i*QL interactive access and documentation

The URL for the **Domonda API Graph*i*QL tool** is:
https://domonda.app/api/public/graphiql

You can provide an authentication token to authenticate access to your Domonda data.
Without a valid token, demo data is provided by the API.

Alternatively, you can use the desktop client Altair (<https://altair.sirmuel.design/>).

For an intro on how to work With GraphQL and the interactive Graph*i*GL tool, we recommend watching this YouTube video:
https://www.youtube.com/watch?v=L5bzHzqUn9M


### Basic GraphQL usage

The complete schema of the API is in [schema.graphql](schema.graphql),
in the GraphQL schema definition language (SDL) that editors, code generators
and AI assistants can read directly.
You can browse all GraphQL query types in the generated documentation:
<https://domonda.github.io/api/doc/schema/query.doc.html>
and the mutations at:
<https://domonda.github.io/api/doc/schema/mutation.doc.html>

Both are generated from the live API with
[gen-graphql-schema/update.sh](gen-graphql-schema/update.sh) (needs Node.js).
Graph*i*QL always shows the current schema, even before they are regenerated.

A connection field (one returning `nodes`) needs a `first` or `last` argument
of at most 1000; the API rejects a query without one.
Only a selection of nothing but `totalCount` works without it.
To read more rows, request `pageInfo { hasNextPage endCursor }` and pass
`endCursor` as the `after` argument of the next query.
A query whose computed cost exceeds 30000 is rejected too;
keep the page sizes of nested connections small.
A query nested deeper than 16 levels is rejected as well.

The API reports a rejected query, and a field that failed while the rest
of the query ran, in the `errors` array of the response.
A failed field is `null` in `data`, so one response can carry both:
check `errors` on every response before using `data`.

Referenced fields always have an extra field for querying the actual data behind them.

Query the data of a client-company identified by the API key:

```gql
{
  currentClientCompany {
    companyRowId
    hasAccounting
    companyByCompanyRowId {
      name
      brandName
      alternativeNames
      mainLocation {
        street
        city
        zip
        country
        vatNo
      }
    }
  }
}
```

`currentClientCompany -> companyRowId` is the ID of the client-company identified by the API key.

If you want to query all documents with the additional information of the importing user, you can achieve this by using the
field `userByImportedBy`, which gets you the associated user.

```gql
{
  query {
    allDocuments(first: 100) {
      nodes {
        rowId
        userByImportedBy {
          firstName
          lastName
        }
      }
    }
  }
}
```

### GraphQL query examples

#### Query all document categories:

```gql
{
  allDocumentCategories(first: 100) {
    nodes {
      rowId
      documentType
      bookingType
      bookingCategory
      description
      emailAlias
      createdAt
    }
  }
}
```

#### Query all documents:

```gql
{
  allDocuments(first: 100) {
    nodes {
      rowId
      categoryRowId
      workflowStepRowId
      name
      title
      language
      tags
      numPages
      numAttachPages
      version
      importedBy
      updatedAt
      createdAt
    }
  }
}
```

The `fulltext` field of a document contains the text extracted (OCR) from its pages.
For documents with more than 50 pages only the text of the first 50 pages is included,
and the `searchText` of `filterDocuments` does not find text on later pages.
[Download the PDF](#document-pdf-download) for the complete content.

#### Query all invoices:

```gql
{
  allInvoices(first: 100) {
    nodes {
      documentRowId
      partnerName
      invoiceNumber
      invoiceDate
      dueDate
      orderNumber
      orderDate
      creditMemo
      net
      total
      vatPercent
      vatPercentages
      discountPercent
      discountUntil
      currency
      conversionRate
      conversionRateDate
      conversionRateSource
      goodsServices
      deliveredFrom
      deliveredUntil
      iban
      bic
    }
  }
}
```

#### All incoming invoices of a month, including payment status

```gql
{
  filterDocuments(first: 100, dateFilterType: INVOICE_DATE, fromDate: "2022-06-01", untilDate: "2022-07-01", documentTypes: [INCOMING_INVOICE], orderBys: [INVOICE_DATE_ASC]) {
    nodes {
      rowId
      documentCategoryByCategoryRowId {
        documentType
      }
      tags
      paymentStatus
      documentMoneyTransactionsByDocumentRowId(first: 10) {
        nodes {
          moneyTransactionByMoneyTransactionRowId {
            bookingDate
            amount
          }
        }
      }
      invoiceByDocumentRowId {
        invoiceDate
        invoiceNumber
        net
        total
        paymentStatus
        paidDate
        invoiceCostCentersByInvoiceDocumentRowId(first: 10) {
          nodes {
            clientCompanyCostCenterByClientCompanyCostCenterRowId {
              number
              description
            }
            amount
          }
        }
        partnerCompanyByPartnerCompanyRowId {
          name
          alternativeNames
          derivedName
        }
        companyLocationByPartnerCompanyLocationRowId {
          main
          street
          city
          zip
          country
          email
          website
          vatNo
          registrationNo
        }
      }
    }
  }
}
```

#### Query invoice booking lines (accounting items):

```gql
{
  invoiceByDocumentRowId(
    documentRowId: "035bda2e-a5a1-445d-a712-6943e803f108"
  ) {
    invoiceAccountingItemsByInvoiceDocumentRowId(first: 100) {
      nodes {
        title
        amount
        amountType
        bookingType
        generalLedgerAccountRowId
        valueAddedTaxRowId
        valueAddedTaxPercentageRowId
      }
    }
  }
}
```

#### Query all delivery notes:

```gql
{
  allDeliveryNotes(first: 100) {
    nodes {
      documentRowId
      partnerCompanyRowId
      invoiceNumber
      noteNumber
      issueDate
      deliveredAt
      netSum
      createdAt
    }
  }
}
```

#### Query all delivery note items:

```gql
{
  allDeliveryNoteItems(first: 100) {
    nodes {
      deliveryNoteDocumentRowId
      posNo
      quantity
      productNo
      gtinNo
      eanNo
      title
    }
  }
}
```

#### Find money transactions:

```gql
{
  filterMoneyTransactions(first: 100, searchText: "My Transaction Reference") {
    nodes {
      rowId
      accountRowId
      type
      partnerName
      partnerIban
      partnerCompanyRowId
      amount
      foreignCurrency
      foreignAmount
      purpose
      bookingDate
      valueDate
      importDocumentRowId
      moneyCategoryRowId
      updatedAt
      createdAt
    }
  }
}
```

#### Load last month's invoices in Google Sheets

1. Open Google Sheets
1. In the app bar, click on Extensions -> Apps Script
1. Add [Moment](https://momentjs.com)
   1. Click on plus in Libraries
   1. Use script ID: `15hgNOjKHUG4UtyZl9clqBbl23sDvWMS8pfDJOyIapZk5RBqwL3i-rlCo`
   1. Click on `Look up`
   1. Use v9 and `Moment` as an identifier
   1. Click on Add
1. Use script:

   ```js
   const DOMONDA_API = "https://domonda.app/api/public/graphql";
   const API_TOKEN = ""; // your personal access token

   function lastMonthImportedInvoices() {
     var lastMonth = Moment.moment(new Date()).subtract(1, "months");
     var invoices = [];
     var after = null;
     // read the documents in pages of at most 1000
     do {
       var options = {
         method: "POST",
         headers: { Authorization: "Bearer " + API_TOKEN },
         contentType: "application/json",
         payload: JSON.stringify({
           // Use our interactive API explorer here https://domonda.app/api/public/graphiql to get the most out of your data.
           query: `query lastMonthImportedInvoices($from: Date!, $until: Date!, $after: Cursor) {
              filterDocuments(first: 1000, after: $after, dateFilterType: IMPORT_DATE, fromDate: $from, untilDate: $until) {
                pageInfo {
                  hasNextPage
                  endCursor
                }
                nodes {
                  invoice: invoiceByDocumentRowId {
                    partnerName
                    partnerVatID: partnerVatRowIdNo
                    invoiceDate
                    invoiceNumber
                    totalInEur
                  }
                }
              }
            }`,
           variables: {
             from: lastMonth.startOf("month").format("YYYY-MM-DD"),
             until: lastMonth.endOf("month").format("YYYY-MM-DD"),
             after: after,
           },
         }),
       };

       var response = UrlFetchApp.fetch(DOMONDA_API, options);

       var json = JSON.parse(response.getContentText());
       var page = json.data.filterDocuments;
       for (const { invoice } of page.nodes) {
         invoices.push(invoice);
       }
       after = page.pageInfo.hasNextPage ? page.pageInfo.endCursor : null;
     } while (after);

     var rows = [];
     for (const invoice of invoices) {
       // skip non-invoices
       if (!invoice) continue;

       // when rows is empty, start with a header row of the invoice's keys
       if (rows.length === 0) {
         rows.push(Object.keys(invoice));
       }

       // first row is always header
       const header = rows[0];

       // add data rows following the header
       const row = [];
       for (const key of header) {
         row.push(invoice[key]);
       }
       rows.push(row);
     }

     const active = SpreadsheetApp.getActive();

     // get or create sheet named YYYY-MM
     const sheetName = lastMonth.format("YYYY-MM");
     let sheet = active.getSheetByName(sheetName);
     if (!sheet) {
       sheet = active.insertSheet();
       sheet.setName(sheetName);
     }

     if (rows.length === 0) {
       sheet.getRange(1, 1).setValue("No data");
     } else {
       sheet.getRange(1, 1, rows.length, rows[0].length).setValues(rows);
     }

     active.setActiveSheet(sheet);
   }
   ```

1. Click on Run
1. A new sheet with data named `YYYY-MM` should be added to the Google Sheet

### GraphQL mutation examples

Besides reading data, the GraphQL API can
[add bank transactions and link them to invoices](#add-bank-transactions-and-link-them-to-invoices),
and create, update and delete the **booking lines** (accounting items) of an
invoice, together with their **cost center** and **cost unit** bookings —
everything the accounting view offers on a document. Every write is attributed
to the `API` user, so it shows up as the editing party in the accounting-item
edit log.

> Mutation arguments and object IDs use the `RowId` suffix (e.g. `rowId`,
> `invoiceDocumentRowId`, `generalLedgerAccountRowId`), consistent with the
> queries above. The `rowId`s of the referenced general ledger account and
> cost center / cost unit are the same IDs returned by their list queries — use
> the [Graph*i*QL explorer](https://domonda.app/api/public/graphiql) to look
> them up. A mutation only ever affects objects of the client-company the API
> key belongs to.

#### Add bank transactions and link them to invoices:

`createBankTransaction` adds a transaction to a bank account of the
client-company and links it to the invoices with the given internal numbers:
the `internalNumber` of the [invoice JSON](#upload-structured-invoice-data-as-json)
uploaded with each document.

```gql
mutation {
  createBankTransaction(input: {
    iban: "DE89 3704 0044 0532 0130 00"   # spaces and case don't matter
    type: INCOMING                        # INCOMING or OUTGOING
    amount: 1200                          # in the account's currency, never negative
    bookingDate: "2026-11-20"
    # Optional:
    valueDate: "2026-11-21"
    partnerName: "Muster I AG"
    partnerIban: "AT611904300234573201"   # partnerBic too, an invalid one is left out
    reference: ["Booking 2026-000123", "Invoice R-2026-17"]
    invoiceInternalNumbers: ["R-2026-17"]
  }) {
    bankTransaction {
      rowId
      amount
      bookingDate
    }
  }
}
```

- **Links:** a number that belongs to no invoice of the client-company, or to
  several, is skipped without an error, like that of an invoice not uploaded
  yet. Several transactions can link to one invoice, like partial payments.
  The domonda app shows a link as a match by the `API` user.
- **Automatic matching:** a new transaction without any link is matched to
  invoices automatically, like a transaction of a bank statement.
- **Sending again:** a transaction with the same `type`, `partnerName`,
  `amount`, `reference` and `bookingDate` on the account is not added twice.
  The mutation returns the existing one and adds its new links, so a failed
  request can be sent again, and sending a transaction again with the number
  of an invoice uploaded later links it.
- **Unique reference:** two payments with the same type, partner, amount and
  booking date therefore count as one. Put a booking number that is unique in
  your system into the `reference` of every transaction.
- **One request at a time:** send the requests for one bank account one after
  another, not in parallel.
- **Only from the API:** the account must get its transactions only through
  this mutation. An account with a bank connection is refused, and bank
  statements must not be uploaded for it either: each bank import can add a
  payment a second time and deletes the unlinked transactions it doesn't
  contain.

Several transactions can go into one request as aliases of the mutation. One
that fails doesn't undo the others.

#### Create an invoice booking line (accounting item):

```gql
mutation {
  createInvoiceAccountingItem(input: {
    invoiceDocumentRowId: "035bda2e-a5a1-445d-a712-6943e803f108"
    generalLedgerAccountRowId: "00000000-0000-0000-0000-000000000000"
    title: "Consulting services"
    bookingType: DEBIT      # DEBIT or CREDIT
    amountType: TOTAL       # TOTAL or NET
    amount: 120
    # VAT is optional:
    valueAddedTaxRowId: "00000000-0000-0000-0000-000000000000"
    valueAddedTaxPercentageRowId: "00000000-0000-0000-0000-000000000000"
  }) {
    invoiceAccountingItem {
      rowId
      title
      amount
      netAmount
      taxAmount
      totalAmount
    }
  }
}
```

#### Add a cost center booking to an accounting item:

```gql
mutation {
  addInvoiceAccountingItemCostCenter(input: {
    invoiceAccountingItemRowId: "00000000-0000-0000-0000-000000000000"
    clientCompanyCostCenterRowId: "00000000-0000-0000-0000-000000000000"
    amount: 100
  }) {
    invoiceAccountingItemCostCenter {
      rowId
      number
      description
      amount
    }
  }
}
```

#### Add a cost unit booking to an accounting item:

```gql
mutation {
  addInvoiceAccountingItemCostUnit(input: {
    invoiceAccountingItemRowId: "00000000-0000-0000-0000-000000000000"
    clientCompanyCostUnitRowId: "00000000-0000-0000-0000-000000000000"
    amount: 100
  }) {
    invoiceAccountingItemCostUnit {
      rowId
      number
      description
      amount
    }
  }
}
```

#### Update an accounting item and a cost center booking:

```gql
mutation {
  updateInvoiceAccountingItem(input: {
    rowId: "00000000-0000-0000-0000-000000000000"
    generalLedgerAccountRowId: "00000000-0000-0000-0000-000000000000"
    title: "Consulting services"
    bookingType: DEBIT
    amountType: TOTAL
    amount: 150
  }) {
    invoiceAccountingItem { rowId amount }
  }
}
```

```gql
mutation {
  updateInvoiceAccountingItemCostCenter(input: {
    rowId: "00000000-0000-0000-0000-000000000000"
    clientCompanyCostCenterRowId: "00000000-0000-0000-0000-000000000000"
    amount: 150
  }) {
    invoiceAccountingItemCostCenter { rowId amount }
  }
}
```

The cost unit booking has an analogous `updateInvoiceAccountingItemCostUnit` mutation.

#### Delete an accounting item or a single cost center / cost unit booking:

Deleting an accounting item also removes its cost center and cost unit bookings.

```gql
mutation {
  deleteInvoiceAccountingItem(input: {
    rowId: "00000000-0000-0000-0000-000000000000"
  }) {
    invoiceAccountingItem { rowId title }
  }
}
```

```gql
mutation {
  deleteInvoiceAccountingItemCostCenter(input: {
    rowId: "00000000-0000-0000-0000-000000000000"
  }) {
    invoiceAccountingItemCostCenter { rowId }
  }
}
```

The cost unit booking has an analogous `deleteInvoiceAccountingItemCostUnit` mutation.

## REST API

### Document PDF download

To request the PDF file for the document with the ID `00000000-0000-0000-0000-000000000000`
(replace zeros with actual UUID hex-code) make the following GET request:

```sh
curl \
  -H "Authorization: Bearer ${DOMONDA_API_KEY}" \
  --fail \
  --remote-name \
  https://domonda.app/api/public/document/00000000-0000-0000-0000-000000000000.pdf
```

To add an audit trail to the PDF or request only the audit trail,
use the following values for the query parameter `auditTrail`:

  - `append`: append the audit trail to the end of the document
  - `prepend`: prepend the audit trail before the first page of the document
  - `configured`: use the audit trail position configured for the client company
  - `only`: download only the audit trail as PDF

To embed the UN/CEFACT format XML into the PDF, add the `embedXML=1` query parameter to the URL.

The default language of the audit trail is German.
To request the audit trail in a different language,
use the query parameter `auditTrailLang` with a language code.

Example URL to download only the audit trail in English:

```
https://domonda.app/api/public/document/00000000-0000-0000-0000-000000000000.pdf?auditTrail=only&auditTrailLang=en
```

### File uploads

File uploads are not using GraphQL, but Multipart MIME HTTP POST requests to the following URL:
`https://domonda.app/api/public/upload`

Note that basic document processing like creating or fixing a PDF file
and rendering page images is done synchronously and
may take up to 5 seconds per page, so adjust timeouts accordingly.

Extracting invoice data is done asynchronously by default.
Set the form field `waitForExtraction` to `true` for synchronous
extraction, where results will be available via GraphQL directly after
the upload request returns (add another 30 seconds to timeouts).

To identify the category of the uploaded document, either the form field `documentCategory`
must be provided, or the form field `documentType` with the additional fields
`bookingType` and `bookingCategory` if their value for the category is non-null/empty.
A combination of `documentType`, `bookingType`, `bookingCategory` uniquely identifies
a document category and may be easier to use than querying document category IDs upfront.

Valid values for `documentType` are:

```txt
INCOMING_INVOICE
OUTGOING_INVOICE
INCOMING_DUNNING_LETTER
OUTGOING_DUNNING_LETTER
INCOMING_DELIVERY_NOTE
OUTGOING_DELIVERY_NOTE
BANK_STATEMENT
CREDITCARD_STATEMENT
FACTORING_STATEMENT
OTHER_DOCUMENT
```

Valid values for `bookingType` are either an empty string (or not provided at all) or:

```txt
CASH_BOOK
CLEARING_ACCOUNT
```

`bookingCategory` is a generic string that may be empty or not provided at all.

Document categories can be queried via GraphQL:
<https://domonda.github.io/api/doc/schema/documentcategory.doc.html>

Example GraphQL query:

```gql
{
  allDocumentCategories(first: 100) {
    nodes {
      rowId
      documentType
      bookingType
      bookingCategory
      description
      emailAlias
    }
  }
}
```

The form field `tag` can be used multiple times to add multiple tags to the document.

The form field `document` must contain a file that serves as the visual representation of the document
and must be one of the following formats: PDF, PNG, JPEG, TIFF

If there is already another document with an identical content hash of the uploaded file
then an error response with the HTTP status code `409: Conflict` is returned.
The body of the response will be a JSON object with the following format:

```json
{
  "error": "Duplicate document content",
  "detail": {
    "documentFileHash": "<SOME_HASH_STRING>",
    "duplicateDocumentIDs": ["00000000-0000-0000-0000-000000000000"]
  }
}
```

If content-hash duplicates are uploaded as overlapping requests where the first request
hasn't had enough time yet to create a document with an ID in the database
then the filename of the first still processing upload is returned as `processingFileName`:

```json
{
  "error": "Duplicate document content",
  "detail": {
    "documentFileHash": "<SOME_HASH_STRING>",
    "processingFileName": "ORIGINAL_FILENAME.pdf"
  }
}
```

By default, the content hash conflict check also includes documents that have been marked as deleted.
To exclude deleted documents from the check, add the form field `allowDuplicateDeleted` with the value `true`.
With `allowDuplicateDeleted=true`, a duplicate of an already deleted document can be uploaded
as a new document.

### File upload with Go SDK

See Go SDK with the package
[github.com/domonda/api/golang/domonda](https://pkg.go.dev/github.com/domonda/api/golang/domonda).

Using this Go package to make API requests saves building the multipart
request by hand (`UploadDocument` does not validate the files before sending them)
and the client package will always be kept up to date
with the API server implementation.

Go function: https://pkg.go.dev/github.com/domonda/api/golang/domonda#UploadDocument

### Upload structured invoice data as JSON

The optional form field `invoice` contains a [JSON file](example/invoice.jsonc)
with the schema [invoice.schema.json](invoice.schema.json) (see https://json-schema.org/).

The JSONC format variant with comments is supported.

Example:

```jsonc
{
  // Optional string or null
  "confirmedBy": "My Custom CRM",
  // Optional string or null
  "partnerName": "Muster I AG",
  // Optional string or null
  "partnerVatId": "ATU10223006",
  // Optional string or null
  "invoiceNumber": "17",
  // Optional string or null
  "internalNumber": null,
  // Optional string with format "YYYY-MM-DD" or null
  "invoiceDate": "2020-10-07",
  // Optional string with format "YYYY-MM-DD" or null
  "dueDate": "2020-10-21",
  // Optional string or null
  "orderNumber": "Auftrag 2020/1234",
  // Optional string with format "YYYY-MM-DD" or null
  "orderDate": "2020-08-15",
  // Optional boolean, false is used when missing
  "creditMemo": false,
  // Optional number or null
  "net": 5610.5,
  // Optional number or null
  "total": 6732.6,
  // Optional number or null
  "vatPercent": 20,
  // Optional array of numbers or null
  "vatPercentages": [20, 20, 20],
  // Optional array of numbers or null
  "vatAmounts": [210, 900, 12.1],
  // Optional number or null
  "discountPercent": 0,
  // Optional string with format "YYYY-MM-DD" or null
  "discountUntil": null,
  // Optional object or null
  "costCenters": {
    // Cost-center "number" as key with net amount as value
    "1000": 1050,
    // Cost-center "number" as key with net amount as value
    "2000": 4500,
    // Cost-center "number" as key with net amount as value
    "9000": 60.5
  },
  // Optional object or null
  "costUnits": {
    // Cost-unit "number" as key with net amount as value
    "100": 5000,
    // Cost-unit "number" as key with net amount as value
    "200": 610.5
  },
  // Optional string or null, 3 character ISO 4217 alphabetic code
  "currency": "EUR",
  // Optional number greater zero or null
  "conversionRate": 1,
  // Optional string with format "YYYY-MM-DD" or null
  "conversionRateDate": "2020-10-07",
  // Optional string or null
  "goodsServices": "Website Design",
  // Optional string with format "YYYY-MM-DD" or null, use for performance period
  "deliveredFrom": "2020-09-01",
  // Optional string with format "YYYY-MM-DD" or null, use as single delivery date
  "deliveredUntil": "2020-09-30",
  // Optional string array
  "deliveryNoteNumbers": ["D12345"],
  // Optional string or null
  "iban": "DE02120300000000202051",
  // Optional string or null
  "bic": "BYLADEM1001",
  // Optional array of accounting-items or null
  "accountingItems": [
    {
      // Required string
      "title": "Test",
      // Required string
      "generalLedgerAccountNumber": "1000",
      // Required enum
      "bookingType": "DEBIT", // or CREDIT
      // Required enum
      "amountType": "NET", // or TOTAL
      // Required number
      "amount": 5000,
      // Optional UUID or null
      "valueAddedTax": "e77d686e-92f2-4c96-a5c1-b7c912327e90", // See: vat-codes-and-percentages.csv
      // Optional number or null
      "valueAddedTaxPercentageAmount": 20
    }
  ]
}
```

If `confirmedBy` is set to a non-empty string, then all values from the JSON
will be marked as confirmed and not overwritten by values from Domonda's automated invoice data extraction.
Upload API confirmations can be overwritten by users of the domonda app if they have sufficient rights.

The optional form field `ebInterface` contains an XML file in the ebInterface 5.0 format as specified at:
<https://www.wko.at/service/netzwerke/ebinterface-aktuelle-version-xml-rechnungsstandard.html>

Reference XML files can be created online at: <https://formular.ebinterface.at/>

Example using the CURL command-line tool with a `documentCategory` ID and multiple `tag` fields and a user-defined `uuid` for the document that must not exist in domonda yet:

```sh
curl -X POST \
  -H "Authorization: Bearer ${DOMONDA_API_KEY}" \
  -H "Content-Type: multipart/form-data" \
  -F "uuid=01505320-42f7-4cff-a930-4669eeb5e999" \
  -F "documentCategory=fe110406-e38d-416a-a8d8-29f0a20f1c8d" \
  -F "document=@example/invoice.pdf" \
  -F "invoice=@example/invoice.jsonc" \
  -F "tag=TagA" \
  -F "tag=TagB" \
  -F "allowDuplicateDeleted=true" \
  -o - \
  https://domonda.app/api/public/upload
```

Example with `documentType`, `bookingType`, `bookingCategory`, `waitForExtraction`
and an ebInterface XML file (replace `my-ebinterface-invoice.xml` with your own file):

```sh
curl -X POST \
  -H "Authorization: Bearer ${DOMONDA_API_KEY}" \
  -H "Content-Type: multipart/form-data" \
  -F "documentType=INCOMING_INVOICE" \
  -F "bookingType=CLEARING_ACCOUNT" \
  -F "bookingCategory=VKxx" \
  -F "document=@example/invoice.pdf" \
  -F "ebInterface=@my-ebinterface-invoice.xml" \
  -F "allowDuplicateDeleted=false" \
  -F "waitForExtraction=true" \
  -o - \
  https://domonda.app/api/public/upload
```

Example with just `documentType` (`bookingType` and `bookingCategory` would be null in the GraphQL query for the document category)
and `waitForExtraction`:

```sh
curl -X POST \
  -H "Authorization: Bearer ${DOMONDA_API_KEY}" \
  -H "Content-Type: multipart/form-data" \
  -F "documentType=OUTGOING_INVOICE" \
  -F "document=@example/invoice.pdf" \
  -F "allowDuplicateDeleted=false" \
  -F "waitForExtraction=true" \
  -o - \
  https://domonda.app/api/public/upload
```

The response will be an HTTP status code 200 message with the created document's UUID in plaintext format:

```txt
HTTP/1.1 200 OK
Content-Type: text/plain

ef059fa4-7288-4b77-8017-adce142e29a8
```

The document ID will be a new v4 random UUID, except if a user-defined `uuid` that does not exist yet in domonda is passed as form field. 

This UUID can be used in the GraphQL document API:
<https://domonda.github.io/api/doc/schema/document.doc.html>

### File upload HTTP response status codes

In case of errors, standard 4xx and 5xx HTTP status code responses will be returned with plaintext error messages in the body.

- 200 OK: Upload was successful
- 400 Bad Request: The request contains invalid data
- 401 Unauthorized: Invalid API key
- 402 Payment Required: The client company is not active or was blocked because of missing payments
- 409 Conflict: A document with the same UUID or file contents already exists
- 500 Internal Server Error: Something unexpected went wrong

### Querying uploaded document data with GraphQL

Just checking if the automated extraction of the uploaded document data has finished
with the UUID returned as plaintext body from the upload request as `rowId`:

```gql
{
  documentByRowId(rowId: "cbd03cbe-5d2f-4f97-bf12-03f1481d6c41") {
    extracted
  }
}
```

Querying invoice data:

```gql
{
  documentByRowId(rowId: "cbd03cbe-5d2f-4f97-bf12-03f1481d6c41") {
    numPages
    tags
    extracted
    invoiceByDocumentRowId {
      partnerName
      invoiceNumber
      invoiceNumberConfirmedBy
      invoiceDate
      invoiceDateConfirmedBy
      dueDate
      dueDateConfirmedBy
      orderNumber
      orderNumberConfirmedBy
      orderDate
      orderDateConfirmedBy
      creditMemo
      net
      netConfirmedBy
      total
      totalConfirmedBy
      vatPercent
      vatPercentConfirmedBy
      vatPercentages
      discountPercent
      discountPercentConfirmedBy
      discountUntil
      discountUntilConfirmedBy
      currency
      currencyConfirmedBy
      conversionRate
      conversionRateDate
      conversionRateSource
      goodsServices
      goodsServicesConfirmedBy
      deliveredFrom
      deliveredFromConfirmedBy
      deliveredUntil
      deliveredUntilConfirmedBy
      iban
      bic
    }
  }
}
```

### Upload company master data as JSON

Updating the master data of a client-company can be done in bulk using the REST API
with JSON data. In general, those API endpoints follow an `upsert` logic,
meaning that if data records can be identified by an ID or name,
they will be updated with the provided data,
else new records will be inserted.

For those endpoints, we also provide a Go SDK with the package
[github.com/domonda/api/golang/domonda](https://pkg.go.dev/github.com/domonda/api/golang/domonda).

Using this Go package to make API requests has the benefit of basic
client-side validation of the data before sending the request
(except for `PostPartners`, see [Error Handling](#error-handling))
and the client package will always be kept up to date
with the API server implementation.

The server is also implemented with Go and uses the standard library
JSON parser, which is documented here: <https://pkg.go.dev/encoding/json>.

The struct types in `github.com/domonda/api/golang/domonda` define the JSON API
where every struct is mapped to a JSON object
with the names of the struct fields used as JSON object value names.
The Go JSON parser detects object values names case insensitive
and object values that are left out in the JSON will have
their types' Go zero value after parsing.

So for example, the following JSON:

```json
{
  "number": "1/200",
  "name": "Account for object 66",
  "category": null,
  "objectNo": "66"
}
```

...can be parsed as `GLAccount` struct:

```go
type GLAccount struct {
	Number   account.Number
	Name     nullable.TrimmedString
	Category nullable.TrimmedString
	ObjectNo account.NullableNumber
}
```

The types used in those structs are from the package [github.com/domonda/go-types](https://pkg.go.dev/github.com/domonda/go-types) and should be self-explanatory.

Just note that `account.Number` is not an integer number,
but an alphanumeric string which has to match the regular expression
`^[0-9A-Za-z][0-9A-Za-z_\-\/:.;,]*$`



#### POST General Ledger Accounts

Go function: https://pkg.go.dev/github.com/domonda/api/golang/domonda#PostGLAccounts

API endpoint: https://domonda.app/api/public/masterdata/gl-accounts

Optional URL query parameters:
* `source`: string describing the source of the data; use your company or service name
* `objectSpecificAccountNos`: pass `true` if the account numbers are specific for objects, meaning that an account number can mean something different per object
* `findByName`: pass `true` to enable case-insensitive name search if GL account is not found by number
* `failOnInvalid`: pass `true` to fail if any account data is invalid (interacts with `useCleanedInvalid`)
* `allOrNone`: pass `true` to run the import in a Postgres transaction where any error will undo all other actions. If `false`, all GL accounts up to the one with the error will be imported
* `useCleanedInvalid`: pass `true` to clean invalid data and import the rest (only effective when `failOnInvalid` is `false`)

Example: `https://domonda.app/api/public/masterdata/gl-accounts?source=MyCompany&objectSpecificAccountNos=true&findByName=true&failOnInvalid=false&allOrNone=true&useCleanedInvalid=true`

The request body is JSON array with objects matching the struct:

```go
type GLAccount struct {
	Number   account.Number         // Alphanumeric account number
	Name     nullable.TrimmedString // Name of the account
	Category nullable.TrimmedString // Higher level description of the account
	ObjectNo account.NullableNumber // Real estate object number
}
```

Example:

```json
[
  {
    "Number": "1/200",
    "Name": "Account for object 66",
    "Category": null,
    "ObjectNo": "66"
  },
  {
    "Number": "9/100",
    "Name": "Other costs"
  }
]
```

#### POST Partner Companies

Existing partner companies are identified by VATIDNo, VendorAccountNumber,
ClientAccountNumber, and Name and then updated.
Else, a new partner company is created.

Go function: https://pkg.go.dev/github.com/domonda/api/golang/domonda#PostPartners

API endpoint: https://domonda.app/api/public/masterdata/partner-companies

Optional URL query parameters:
  - `failOnInvalid`: If true, the function will fail if any partner data is invalid (interacts with `useCleanedInvalid`).
  - `useCleanedInvalid`: If true, the function will clean invalid partner data and use what's left. If false, invalid partner will be skipped.
  - `allOrNone`: If true, the function will import either all partners or none in case of any error using a Postgres transaction.
  - `source`: The source of the partner data; use your company or service name.

The request body is JSON array with objects matching the struct:

```go
type Partner struct {
	Name             notnull.TrimmedString
	AlternativeNames notnull.StringArray // used when merging

	// main location
	Street    nullable.TrimmedString
	City      nullable.TrimmedString
	ZIP       nullable.TrimmedString
	Country   country.NullableCode
	Phone     nullable.TrimmedString
	Email     email.NullableAddress
	Website   nullable.TrimmedString
	CompRegNo nullable.TrimmedString
	TaxIDNo   nullable.TrimmedString
	VATIDNo   vat.NullableID

	// partner accounts
	VendorAccountNumber account.NullableNumber // "" means not set -> will not create a partner account
	ClientAccountNumber account.NullableNumber // "" means not set -> will not create a partner account

	// A single payment bank account for the partner.
	// IBAN and BIC are well suited as CSV columns.
	IBAN bank.NullableIBAN
	BIC  bank.NullableBIC
	// More payment bank accounts for the partner.
	// As struct better suited for JSON import.
	BankAccounts []bank.Account
}
```

The response is a JSON array with one object per request partner JSON object
with the following object members.

How the input from the request was normalized and used:
  - `NormalizedInput` (how the request input was normalized and used)
  - `InputWarnings` (warnings from validation and normalization)

Created or updated partner data, only present when data exists:
  - `PartnerCompany`
  - `PartnerLocations`
  - `VendorAccount`
  - `ClientAccount`
  - `PaymentPresets`

Result on partner level:
  - `State` (one of `"UNCHANGED"`, `"UPDATED"`, `"CREATED"`, `"ERROR"`)
  - `Error` (error message in case of `"State": "ERROR"` )

Example:

```sh
curl -X POST \
  -H "Authorization: Bearer ${DOMONDA_API_KEY}" \
  -H "Content-Type: application/json" \
  --data '[{"Name":"Beispiel GmbH","Street":"Ringstrasse","ZIP":"10115","City":"Berlin","Country":"DE","Email":"contact@example.com","ClientAccountNumber":"K1","VendorAccountNumber":"L1"}]' \
  -o - \
  https://domonda.app/api/public/masterdata/partner-companies
```


#### POST Bank Accounts

Existing bank accounts are identified by their IBAN and then updated instead of inserted.

Go function: https://pkg.go.dev/github.com/domonda/api/golang/domonda#PostBankAccounts

API endpoint: https://domonda.app/api/public/masterdata/bank-accounts

Optional URL query parameters:
* `failOnInvalid`: pass `true` to fail if any account data is invalid
* `allOrNone`: pass `true` to run the import in a Postgres transaction where any error will undo all other actions
* `source`: string describing the source of the data; use your company or service name

The request body is JSON array with objects matching the struct:

```go
type BankAccount struct {
	IBAN     bank.IBAN
	BIC      bank.BIC
	Currency money.Currency
	Holder   notnull.TrimmedString

	// Optional
	AccountNumber nullable.TrimmedString
	Name          nullable.TrimmedString
	Description   nullable.TrimmedString
}
```

#### POST Real Estate Objects

The following endpoint updates or inserts instances of the `RealEstateObject` class
using the `Number` property as the identifier for objects.

Go function: https://pkg.go.dev/github.com/domonda/api/golang/domonda#PostRealEstateObjects

API endpoint: https://domonda.app/api/public/masterdata/real-estate-objects

Optional URL query parameters:
* `source`: string describing the source of the data; use your company or service name

The request body is a JSON array of objects matching the struct:

```go
type RealEstateObject struct {
	Type                 RealEstateObjectType
	Number               account.Number
	AccountingArea       account.NullableNumber
	UserAccount          account.NullableNumber
	Description          nullable.TrimmedString
	StreetAddress        notnull.TrimmedString
	AlternativeAddresses nullable.StringArray
	ZipCode              nullable.TrimmedString
	City                 nullable.TrimmedString
	Country              country.Code
	BankAccounts         []bank.Account
	Active               bool
}
```

`RealEstateObjectType` is an enum with the following string values:

```go
type RealEstateObjectType string //#enum

const (
	RealEstateObjectTypeWEG     RealEstateObjectType = "WEG" // Wohnungseigentümergemeinschaft
	RealEstateObjectTypeHI      RealEstateObjectType = "HI"
	RealEstateObjectTypeSUB     RealEstateObjectType = "SUB"
	RealEstateObjectTypeKREIS   RealEstateObjectType = "KREIS"
	RealEstateObjectTypeMANDANT RealEstateObjectType = "MANDANT"
	RealEstateObjectTypeMRG     RealEstateObjectType = "MRG" // Objekt unterliegt dem Mietrechtsgesetz (MRG)
	RealEstateObjectTypeMHV     RealEstateObjectType = "MHV" // Miethausverwaltung
	RealEstateObjectTypeSEV     RealEstateObjectType = "SEV" // Sondereigentumsverwaltung
	RealEstateObjectTypeHBH     RealEstateObjectType = "HBH" // Hauptbuchhaltung
)
```

#### POST Custom Object Class Instances

The following endpoint updates or inserts instances of a custom object class
using the property `idPropName` as the identifier for the objects.

Go function: https://pkg.go.dev/github.com/domonda/api/golang/domonda#PostObjectInstancesWithIDProp

API endpoint schema: https://domonda.app/api/public/masterdata/upsert-objects/{className}/id-prop/{idPropName}

Replace `{className}` with the name of the custom object class and
`{idPropName}` with the name of the property that is used as the identifier for the objects.

Optional URL query parameters:
* `source`: string describing the source of the data; use your company or service name

The request body is a JSON array of objects with keys matching the property names of the class.

The properties of a class can be queried with the GraphQL API using the following query
(replace `RealEstateObject` with the name of your custom class):

```graphql
{
  objectClassProps(first: 100, className: "RealEstateObject") {
    nodes {
      rowId
      name
      type
      required
      options
      description
    }
  }
}
```

### GET document's custom fields

Returns custom document fields parsed from the document's fulltext,
which covers only the first 50 pages of a document.


### Example
Request:
```bash
#!/bin/bash

TOKEN="your API key"
doc_id="document ID"

curl https://domonda.app/api/public/document/${doc_id}/custom-fields/ \
    -H "Authorization: Bearer ${TOKEN}"
```

Response:
```json
[
  {
    "name":"field1",
    "value":"KundenNr. 14392"
  }
]
```

## MCP Server (AI assistant access)

The Domonda **Model Context Protocol (MCP)** server lets AI assistants —
Claude, ChatGPT, and any MCP-capable agent — read your company's financial
data and (optionally) upload documents, using natural language. It is a fourth
interface alongside the GraphQL and REST APIs.

The server speaks the [Model Context Protocol](https://modelcontextprotocol.io)
over Streamable HTTP at:

    https://domonda.app/api/mcp/

**Authentication** uses the same Bearer API key as the GraphQL and REST APIs
(see [Authentication](#authentication)), or an interactive OAuth sign-in for AI
clients that support it. OAuth users must be admins or super-admins at the
target company. All query tools are read-only; the only write tool is
`add_document`, which uploads a file through the same pipeline as the public
REST upload endpoint.

Full documentation, per-client setup guides (Claude Code, Claude Desktop,
ChatGPT, OpenClaw), the tool reference, and curl examples are in
**[`mcp/`](./mcp/)**.

## Go SDK

The Domonda API provides a Go SDK that offers type-safe access to the document upload and master data REST API endpoints, with client-side validation for most of them.

### Installation

Install the SDK using Go modules:

```bash
go get github.com/domonda/api/golang/domonda
```

### Migrating from github.com/ungerik/go-fs

`UploadDocument` takes its files as `fs.FileReader` of
[unger.software/go-fs](https://pkg.go.dev/unger.software/go-fs) v1,
which replaces the pre-v1 package `github.com/ungerik/go-fs`.
The two `FileReader` interfaces are not compatible
(for example `ReadAll` and `ContentHash` take a `context.Context` in v1),
so code that passes a `github.com/ungerik/go-fs` file no longer compiles.
Change its import to `unger.software/go-fs`:

```diff
-import fs "github.com/ungerik/go-fs"
+import "unger.software/go-fs"
```

Calls like `fs.File("invoice.pdf")` and `fs.NewMemFile(name, data)` stay the same.

Upload errors with a response status other than 200 are of type `*domonda.StatusError`,
which has the `StatusCode` (409 for a duplicate document)
and the error `Message` of the server:

```go
var statusErr *domonda.StatusError
if errors.As(err, &statusErr) && statusErr.StatusCode == http.StatusConflict {
    // The document was uploaded before
}
```

### Package Documentation

Full package documentation is available at: https://pkg.go.dev/github.com/domonda/api/golang/domonda

### Key Features

- **Type Safety**: All API requests use strongly-typed structs
- **Client-Side Validation**: GL account, bank account and real estate object data is validated before sending requests to reduce errors
- **Automatic JSON Handling**: Structs are automatically marshaled to/from JSON
- **Error Handling**: Clear error messages for validation and API errors
- **Always Up-to-Date**: The SDK is updated together with the server API

### Usage Examples

#### Upload a Document

```go
import (
    "context"
    "github.com/domonda/api/golang/domonda"
    "github.com/domonda/go-types/uu"
    "unger.software/go-fs"
)

func uploadDocument() error {
    ctx := context.Background()
    apiKey := "YOUR_API_KEY"
    categoryID := uu.IDMustFromString("YOUR_CATEGORY_ID")

    documentFile := fs.File("invoice.pdf")
    invoiceFile := fs.File("invoice.json")

    documentID, err := domonda.UploadDocument(
        ctx,
        apiKey,
        categoryID,
        documentFile,
        invoiceFile,
        "tag1", "tag2",
    )
    if err != nil {
        return err
    }

    // Use documentID for further operations
    println("Uploaded document:", documentID.String())
    return nil
}
```

#### Import Partner Companies

```go
import (
    "context"
    "github.com/domonda/api/golang/domonda"
    "github.com/domonda/go-types/account"
    "github.com/domonda/go-types/country"
    "github.com/domonda/go-types/notnull"
    "github.com/domonda/go-types/nullable"
)

func importPartners() error {
    ctx := context.Background()
    apiKey := "YOUR_API_KEY"

    partners := []*domonda.Partner{
        {
            Name:    notnull.TrimmedString("Example Company GmbH"),
            Street:  nullable.TrimmedString("Hauptstrasse 123"),
            City:    nullable.TrimmedString("Berlin"),
            ZIP:     nullable.TrimmedString("10115"),
            Country: country.NullableCode("DE"),
            VendorAccountNumber: account.NullableNumber("L1000"),
            ClientAccountNumber: account.NullableNumber("K2000"),
        },
    }

    results, err := domonda.PostPartners(
        ctx,
        apiKey,
        partners,
        false, // failOnInvalid
        true,  // useCleanedInvalid
        false, // allOrNone
        "MyERP", // source
    )
    if err != nil {
        return err
    }

    // Check results
    for i, result := range results {
        switch result.State {
        case domonda.ImportStateCreated:
            println("Partner", i, "created")
        case domonda.ImportStateUpdated:
            println("Partner", i, "updated")
        case domonda.ImportStateUnchanged:
            println("Partner", i, "unchanged")
        case domonda.ImportStateError:
            println("Partner", i, "error:", result.Error)
        }
    }

    return nil
}
```

#### Import General Ledger Accounts

```go
import (
    "context"
    "github.com/domonda/api/golang/domonda"
    "github.com/domonda/go-types/account"
    "github.com/domonda/go-types/nullable"
)

func importGLAccounts() error {
    ctx := context.Background()
    apiKey := "YOUR_API_KEY"

    accounts := []*domonda.GLAccount{
        {
            Number:   account.Number("1000"),
            Name:     nullable.TrimmedString("Cash"),
            Category: nullable.TrimmedString("Assets"),
        },
        {
            Number:   account.Number("4000"),
            Name:     nullable.TrimmedString("Sales Revenue"),
            Category: nullable.TrimmedString("Revenue"),
        },
    }

    results, err := domonda.PostGLAccounts(
        ctx,
        apiKey,
        accounts,
        false, // findByName
        false, // objectSpecificAccountNos
        false, // failOnInvalid
        true,  // allOrNone
        "MyERP", // source
    )
    if err != nil {
        return err
    }

    // Check results
    for i, result := range results {
        if result.State == domonda.ImportStateError {
            println("Account", i, "error:", result.Error)
        } else {
            println("Account", result.NormalizedNumber, "imported with state:", result.State)
        }
    }

    return nil
}
```

#### Import Bank Accounts

```go
import (
    "context"
    "github.com/domonda/api/golang/domonda"
    "github.com/domonda/go-types/bank"
    "github.com/domonda/go-types/money"
    "github.com/domonda/go-types/notnull"
)

func importBankAccounts() error {
    ctx := context.Background()
    apiKey := "YOUR_API_KEY"

    accounts := []*domonda.BankAccount{
        {
            IBAN:     bank.IBAN("DE89370400440532013000"),
            BIC:      bank.BIC("COBADEFFXXX"),
            Currency: money.Currency("EUR"),
            Holder:   notnull.TrimmedString("Example Company GmbH"),
        },
    }

    results, err := domonda.PostBankAccounts(
        ctx,
        apiKey,
        accounts,
        false, // failOnInvalid
        true,  // allOrNone
        "MyERP", // source
    )
    if err != nil {
        return err
    }

    // Check results
    for i, result := range results {
        if result.State == domonda.ImportStateError {
            println("Bank account", i, "error:", result.Error)
        } else {
            println("Bank account", result.IBAN, "imported with state:", result.State)
        }
    }

    return nil
}
```

#### Import Real Estate Objects

```go
import (
    "context"
    "github.com/domonda/api/golang/domonda"
    "github.com/domonda/go-types/account"
    "github.com/domonda/go-types/country"
    "github.com/domonda/go-types/notnull"
    "github.com/domonda/go-types/nullable"
)

func importRealEstateObjects() error {
    ctx := context.Background()
    apiKey := "YOUR_API_KEY"

    objects := []*domonda.RealEstateObject{
        {
            Type:          domonda.RealEstateObjectTypeWEG,
            Number:        account.Number("001"),
            StreetAddress: notnull.TrimmedString("Musterstrasse 10"),
            City:          nullable.TrimmedString("Berlin"),
            ZipCode:       nullable.TrimmedString("10115"),
            Country:       country.Code("DE"),
            Active:        true,
        },
    }

    err := domonda.PostRealEstateObjects(
        ctx,
        apiKey,
        objects,
        "MyPropertyManagement", // source
    )
    if err != nil {
        return err
    }

    println("Real estate objects imported successfully")
    return nil
}
```

### Error Handling

All SDK functions return errors that should be checked.
`PostGLAccounts`, `PostBankAccounts` and `PostRealEstateObjects` validate their input
and return validation errors before any network request is made.
`PostPartners` sends the partners without validating them, so call `Partner.Validate()` yourself:

```go
partner := &domonda.Partner{
    Name: notnull.TrimmedString(""), // Invalid: empty name
}

err := partner.Validate()
if err != nil {
    // Handle validation error before making API call
    println("Validation error:", err.Error())
}
```

### Import States

When importing data, the API returns the state of each imported item:

- `UNCHANGED`: Item already exists with identical data
- `UPDATED`: Existing item was updated with new data
- `CREATED`: New item was created
- `ERROR`: Import failed for this item (check the Error field for details)

### Query Parameters

Most import functions support optional query parameters to control behavior:

- **source**: Identifier for the data source (your company/service name)
- **failOnInvalid**: Fail immediately if any data is invalid
- **allOrNone**: Use a transaction - import all items or none on error
- **useCleanedInvalid**: Clean invalid data and import what's valid
- **findByName**: Search for existing items by name if not found by ID
- **objectSpecificAccountNos**: Append object numbers to account numbers

### Types

The SDK uses types from [github.com/domonda/go-types](https://pkg.go.dev/github.com/domonda/go-types):

- `notnull.TrimmedString`: Required string that cannot be null or empty
- `nullable.TrimmedString`: Optional string that can be null
- `account.Number`: Alphanumeric account number (matches regex `^[0-9A-Za-z][0-9A-Za-z_\-\/:.;,]*$`)
- `bank.IBAN`: Validated IBAN
- `bank.BIC`: Validated BIC/SWIFT code
- `vat.ID`: Validated VAT ID
- `country.Code`: ISO 3166-1 alpha-2 country code
- `money.Currency`: ISO 4217 currency code
- `money.Amount`: Monetary amount
- `date.Date`: Date without time
- `uu.ID`: UUID

These types provide automatic validation and normalization.

### PUT iDWELL CRM ticket
Upserts an iDWELL CRM ticket

### Example
Request:
```bash
#!/bin/bash

TOKEN="your API key"

curl -X PUT https://domonda.app/api/public/idwell/crm-ticket/ \
    -H "Authorization: Bearer ${TOKEN}" \
    -H "Content-Type: application/json" \
    -d '{CRM ticket...}'
```
