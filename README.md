# IMT Calc

A small console application written in Go for calculating BMI (Body Mass Index).

I made this project as a learning practice to work with user input, simple math
calculations, and `switch` conditions.

## What The Program Does

- asks the user to enter weight in kilograms;
- asks the user to enter height in meters;
- calculates BMI using the formula:

```text
BMI = weight / height²
```

- shows the calculated result;
- prints a text category, for example `Normal`, `Overweight`, or
  `Obesity class 1`.

## Technologies

- Go
- standard packages `fmt` and `math`

## How To Run

Go needs to be installed first.

After that, run this command in the project folder:

```bash
go run main.go
```

You can also build the program:

```bash
go build
```

## Example

```text
Введіть вашу вагу в кліграмах: 70
Ваша вага 70 кг
Введіть ваш ріст в метрах: 1.75
Ваш ріст 1.75 м
Ваші ІМТ 22.86
Результат: Норма
```

## Project Structure

```text
.
├── go.mod
├── main.go
└── README.md
```

## What I Practiced

- working with console input;
- using `float64` variables;
- doing math calculations;
- using `math.Pow`;
- writing conditional logic with `switch`.

## Note

This program is a learning project and does not replace medical advice.
