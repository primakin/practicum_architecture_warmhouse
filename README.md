# Project_template

Это шаблон для решения проектной работы. Структура этого файла повторяет структуру заданий. Заполняйте его по мере работы над решением.

# Задание 1. Анализ и планирование

<aside>

Чтобы составить документ с описанием текущей архитектуры приложения, можно часть информации взять из описания компании и условия задания. Это нормально.

</aside

### 1. Описание функциональности монолитного приложения

**Управление отоплением:**

- пользователи могут включать и выключать отопление в своих домах;
- система поддерживает команды управления отоплением.

**Мониторинг температуры:**

- пользователи могут просматривать текущую температуру в своих домах через веб-интерфейс;
- система поддерживает команды проверки температуры.

### 2. Анализ архитектуры монолитного приложения

Приложение представляет из себя монолит. Внутри монолита компоненты взаимодействуют синхронно, запросы обрабатываются последовательно.
Язык программирования: Go.
СУБД: PostgresSQL.

### 3. Определение доменов и границы контекстов

#### As-Is

- Домен: управление системами отопления
	- Контекст: управление сенсорами (добавление/удаление сенсоров, установка значения)
	- Контекст: мониторинг температуры (запрос значений датчиков температуры)

#### To-Be

- Домен: управление умным домом
	- Поддомен: управление аккаунтами
		- Контекст: регистрация/удаление аккаунтов
		- Контекст: получение сведений о пользователе
	- Поддомен: управление устройствами
		- Контекст: добавление/удаление устройств
		- Контекст: отправка команд устройствам
		- Контекст: интеграция с устройствами по конкретным протоколам
	- Поддомен: управление телеметрией 
		- Контекст: сбор и хранение телеметрии
	- Поддомен: автоматизация
		- Контекст: создание/удаление сценариев автоматизации
		- Контекст: обработка (выполнение) сценариев автоматизации


### **4. Проблемы монолитного решения**

- масштабируемость приложения затруднена, т.к. монолит сложно масштабировать по частям;
- развертывание требует остановки всего приложения, что может негативно сказаться на пользовательском опыте;
- из-за высокой связности компонентов изменения в коде одного компонента монолита могут привести к регрессу в соседних компонентах;
- параллельная работа над приложением нескольких команд может быть осложнена из-за нечетких зон ответственности.

### 5. Визуализация контекста системы — диаграмма С4

[Диаграмма контекста](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/warmhouse_context.png)

# Задание 2. Проектирование микросервисной архитектуры

**Диаграмма контейнеров (Containers)**

[Containers](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/warmhouse_containers.png)

**Диаграмма компонентов (Components)**

[Automation service](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/warmhouse_automation_component.png)
[Device integration service](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/warmhouse_device_integration_component.png)
[Device management service](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/warmhouse_device_management_component.png)
[Telemetry service](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/warmhouse_telemetry_component.png)
[User management service](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/warmhouse_user_component.png)

**Диаграмма кода (Code)**

[Automation editor](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/automation_code.png)

# Задание 3. Разработка ER-диаграммы

[ER](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/diagrams/er_diagram.png)

# Задание 4. Создание и документирование API

### 1. Тип API

REST API, т.к. микросервисам нужен немедленный ответ на запрос.

### 2. Документация API

[OpenAPI](https://github.com/primakin/practicum_architecture_warmhouse/blob/warmhouse/api/openapi.yaml)

# Задание 5. Работа с docker и docker-compose

Перейдите в apps.

Там находится приложение-монолит для работы с датчиками температуры. В README.md описано как запустить решение.

Вам нужно:

1) сделать простое приложение temperature-api на любом удобном для вас языке программирования, которое при запросе /temperature?location= будет отдавать рандомное значение температуры.

Locations - название комнаты, sensorId - идентификатор названия комнаты

```
	// If no location is provided, use a default based on sensor ID
	if location == "" {
		switch sensorID {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	// If no sensor ID is provided, generate one based on location
	if sensorID == "" {
		switch location {
		case "Living Room":
			sensorID = "1"
		case "Bedroom":
			sensorID = "2"
		case "Kitchen":
			sensorID = "3"
		default:
			sensorID = "0"
		}
	}
```

2) Приложение следует упаковать в Docker и добавить в docker-compose. Порт по умолчанию должен быть 8081

3) Кроме того для smart_home приложения требуется база данных - добавьте в docker-compose файл настройки для запуска postgres с указанием скрипта инициализации ./smart_home/init.sql

Для проверки можно использовать Postman коллекцию smarthome-api.postman_collection.json и вызвать:

- Create Sensor
- Get All Sensors

Должно при каждом вызове отображаться разное значение температуры

Ревьюер будет проверять точно так же.


