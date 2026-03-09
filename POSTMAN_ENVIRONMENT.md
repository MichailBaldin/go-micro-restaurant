# Postman environment variables

Create these variables manually.

## Required

- `baseUrl` = `http://localhost:8080`
- `adminEmail` = `admin@test.com`
- `adminPassword` = `pass1234`
- `clientName` = `Mick`
- `clientEmail` = a unique email for each fresh registration run, for example `mick1@test.com`
- `clientPassword` = `password123`

## Filled automatically by the collection

- `adminAccessToken`
- `clientAccessToken`
- `item1Id`
- `item2Id`
- `item3Id`
- `item4Id`
- `menuId`
- `orderId`

## Suggested run order

1. Admin Login
2. Create Item 1
3. Create Item 2
4. Create Item 3
5. Create Item 4
6. Create Menu
7. Attach Item 1
8. Attach Item 2
9. Attach Item 3
10. Attach Item 4
11. Activate Menu
12. Register Client
13. Login Client
14. Get Active Menu
15. Create Order
16. Get Order By ID
17. List My Orders
