
import 'package:flutter/material.dart';

void main() {
  runApp(const MyApp());
}

class MyApp extends StatelessWidget {
  const MyApp({super.key});

  @override
  Widget build(BuildContext context) {
    return const MaterialApp(
      debugShowCheckedModeBanner: false,
      home: Kalkulator(),
    );
  }
}

class Kalkulator extends StatefulWidget {
  const Kalkulator({super.key});

  @override
  State<Kalkulator> createState() => _KalkulatorState();
}

class _KalkulatorState extends State<Kalkulator> {
  String angka1 = '';
  String angka2 = '';
  String operator = '';
  String hasil = '0';

  void tombol(String nilai) {
    setState(() {
      if (nilai == 'C') {
        angka1 = '';
        angka2 = '';
        operator = '';
        hasil = '0';
      } 
      else if (nilai == '+' ||
          nilai == '-' ||
          nilai == 'x' ||
          nilai == '/') {
        if (angka1.isNotEmpty) {
          operator = nilai;
        }
      } 
      else if (nilai == '=') {
        if (angka1.isNotEmpty &&
            angka2.isNotEmpty &&
            operator.isNotEmpty) {
          double a = double.parse(angka1);
          double b = double.parse(angka2);
          double total = 0;

          if (operator == '+') {
            total = a + b;
          } else if (operator == '-') {
            total = a - b;
          } else if (operator == 'x') {
            total = a * b;
          } else if (operator == '/') {
            if (b == 0) {
              hasil = 'Tidak bisa dibagi 0';
              return;
            }
            total = a / b;
          }

          hasil = total.toString();
          angka1 = hasil;
          angka2 = '';
          operator = '';
        }
      } 
      else {
        if (operator.isEmpty) {
          angka1 += nilai;
        } else {
          angka2 += nilai;
        }
        hasil = angka1 + operator + angka2;
      }
    });
  }

  Widget tombolKalkulator(String teks) {
    return Expanded(
      child: Padding(
        padding: const EdgeInsets.all(5),
        child: ElevatedButton(
          onPressed: () => tombol(teks),
          style: ElevatedButton.styleFrom(
            backgroundColor: Colors.blueGrey,
            padding: const EdgeInsets.all(20),
          ),
          child: Text(
            teks,
            style: const TextStyle(
              fontSize: 24,
              color: Colors.white,
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Kalkulator Flutter'),
        backgroundColor: Colors.blue,
      ),

      body: Column(
        children: [
          const SizedBox(height: 15),

          const Text(
            'Nama: Ahmad Faris Haliq',
            style: TextStyle(
              fontSize: 18,
              fontWeight: FontWeight.bold,
            ),
          ),

          const Text(
            'NIM: D0426307',
            style: TextStyle(
              fontSize: 16,
            ),
          ),

          const SizedBox(height: 20),

          Container(
            alignment: Alignment.centerRight,
            padding: const EdgeInsets.all(25),
            child: Text(
              hasil,
              style: const TextStyle(fontSize: 35),
            ),
          ),

          const Spacer(),

          Row(children: [
            tombolKalkulator('7'),
            tombolKalkulator('8'),
            tombolKalkulator('9'),
            tombolKalkulator('/'),
          ]),

          Row(children: [
            tombolKalkulator('4'),
            tombolKalkulator('5'),
            tombolKalkulator('6'),
            tombolKalkulator('x'),
          ]),

          Row(children: [
            tombolKalkulator('1'),
            tombolKalkulator('2'),
            tombolKalkulator('3'),
            tombolKalkulator('-'),
          ]),

          Row(children: [
            tombolKalkulator('C'),
            tombolKalkulator('0'),
            tombolKalkulator('='),
            tombolKalkulator('+'),
          ]),
        ],
      ),
    );
  }
}
