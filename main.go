package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func basicOpenClose() {
	// Открытие файла или создание его если файла нет
	file, err := os.Open("example.txt")
	if err != nil {
		file, err = os.Create("example.txt")
		if err != nil {
			log.Fatal(err)
		}
	}
	defer file.Close()

	// Открытие файла с указанием режимов
	complexFile, err := os.OpenFile("complex.txt", os.O_RDWR|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("Ошибка файла %v", err)
	}
	defer complexFile.Close()
}

func readFile() {
	// Способ 1 : Чтение файлов целиком(для небольших файлов)
	data, err := os.ReadFile("example.txt")
	if err != nil {
		log.Fatalf("Ошибка чтения файла %v", err)
	}
	fmt.Println("Содержимое файла:")
	fmt.Println(string(data))

	// Способ 2 : Чтение файла построчно
	file, err := os.OpenFile("complex.txt", os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("Ошибка чтения файла: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 1
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("\n%d - %s", lineNum, line)
		lineNum++
	}
	if err = scanner.Err(); err != nil {
		log.Fatalf("Ошибка сканнера: %v", err)
	}

	// Способ 3 : Чтение кусков файлов (больших)
	// Дописать
}

func writeFile() {
	// Способ 1 : Простая запись в файл(перезапись)
	data := []byte("первая строка\nвторая ")
	err := os.WriteFile("output.txt", data, 0644)
	if err != nil {
		log.Fatalf("Ошибка записи в файл: %v", err)
	}
	fmt.Println("\nФайл записан")

	// Способ 2 : Буферезированный ввод
	file, err := os.OpenFile("outputbuf.txt", os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("Ошибка открытия файла : %v", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for i := 1; i < 5; i++ {
		input := fmt.Sprintf("Строка номер %d\n", i)
		_, err = writer.WriteString(input)
		if err != nil {
			log.Fatalf("Ошибка записи в файл")
		}
	}
	writer.Flush() // сбрасываем writer с буферизацией
	fmt.Println("Файл outputbuf.txt успешно создан и записан")

	// Способ 3 : Добавление в конец файла
	fileappend, err := os.OpenFile("appendFile.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("Ошибка открытия файла: %v", err)
	}
	defer fileappend.Close()

	fileappend.WriteString("Запись\n")
}

func readingFiles() {
	file, err := os.OpenFile("pavel.txt", os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("Ошибка открытия файла: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}
	if err = scanner.Err(); err != nil {
		log.Fatalf("Ошибка scanner %v", err)
	}
}

func formatInput() {
	file, _ := os.OpenFile("formatinput.txt", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)

	defer file.Close()
	var name = "Pavel"
	var age = 18
	fmt.Fprintf(file, "%s,%d", name, age)
}

func pathFiles() {
	fullPath := filepath.Join("user", "home", "grab.txt")

	dir := filepath.Dir(fullPath)   // получаем путь файла
	base := filepath.Base(fullPath) // получаем сам файл
	ext := filepath.Ext(fullPath)   // получаем расширение файла
	fmt.Println(dir, base, ext)
}

func crDelDir() {
	err := os.Mkdir("mydir", 0755)
	if err != nil {
		log.Fatalf("Ошибка создания директории %v", err)
	}

	err = os.MkdirAll("dir/pavel", 0755)
	os.Remove("mydir")
}

func main() {
	basicOpenClose()
	readFile()
	writeFile()
	readingFiles()
	formatInput()
	pathFiles()
	crDelDir()
}
