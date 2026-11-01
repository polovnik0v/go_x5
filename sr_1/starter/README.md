# Starter СР-1

Реализуйте `AnalyzeSales` в файле `analytics.go`. Не меняйте названия, типы полей
и сигнатуру функции: по ним запускаются автотесты.

```bash
go test ./...
gofmt -w .
```

Перед сдачей добавьте в этот README краткое описание алгоритма и его сложности.


## Алгоритм
Функция AnalyzeSales за один проход по срезу sales формирует отчёт:

1. Инициализируется Report с созданной пустой картой RevenueByCategory (make(...)), чтобы для пустого входа вернулась не nil-карта.

2. Для каждой записи:

- если Cancelled — пропускаем до валидации

- проверяем запись на корреткность

- для валидной записи накапливаем RevenueKopecks, UnitsSold, RevenueByCategory, quantityByProduct[Product]

3. Отдельным проходом по quantityByProduct выбирается TopProduct: 
- `qty > bestQty` по дефолту
- при равенстве qty и bestQty — лексикографически меньшее имя `product < bestProduct`

Исходный срез не изменяется

### Сложность
**Время: O(n)**

Есть 2 невложенных цикла: проход по `sales` — O(n), проход по `productQuantities` — O(k). Итовое время — O(n + k). Тк k < n, k можно отбросить и оценивать по n => O(n)


**Память:**

O(c + k), где c — число уникальных категорий `RevenueByCategory`, k — число уникальных товаров `productQuantities`