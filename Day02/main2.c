#include <stdio.h>
#include <string.h>
#define SIZE 6
int letters[SIZE];
int remainingLetters = 0;
/* obs: era mais fácil só somar as letras,
   multiplicar por 6 + as distâncias ao saltar de uma pra outra,
   pq sempre - começa posição 0, anda 6 pra cada outro 0, 
             - depois vai pra posição 5, anda 6 pra cada outro 5
			 - repete pros outros números
 */

char* getInput() {
	return "rybryb\0";
}

int getNumber(char c) {
	switch (c) {
		case 'r': return 0;
				  break;
		case 'o': return 1;
				  break;
		case 'y': return 2;
				  break;
		case 'g': return 3;
				  break;
		case 'b': return 4;
				  break;
		case 'v': return 5;
				  break;
	}
}

void preProcessInput(char *input) {
	memset(letters, 0, sizeof(letters));
	while (*input) {
		int index = getNumber(*input);
		input++;
		//printf("%d\n", index);
		letters[index]++;
		remainingLetters++;
	}
}

int trueMod(int a, int b) {
	// mod in C can return negatives...
	int r = a % b;
	return (r < 0) ? r + b : r;
}

int getMovement(int current, int next) {
	int movement = trueMod(next - current, SIZE);
	if (movement == 0) movement = SIZE;
	//printf("%d\n", movement); // to debug
	return movement;
}

int getNextLetter(int current) {
	int tries = 0;
	while (tries < SIZE) {
		tries++;
		if (letters[current]>0) {
			letters[current]--;
			return current;
		}
		current = trueMod(current - 1, SIZE);
	}
	printf("something went wrong...");
	return 0;
}

int processInput(char *input) {
	int count = 0;
	char *p = input;
	int current = 0;
	while (remainingLetters > 0) {
		int next = getNextLetter(current);
		count += getMovement(current, next);
		current = next;
		remainingLetters--;
	}
	return count;
}

int main(int argc, char **argv) {
	char *input;
	if (argc == 2) {
		input = argv[1];
	} else {
		input = getInput();
	}
	preProcessInput(input);
	int result = processInput(input);
	printf("%d\n", result);
}

