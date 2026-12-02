#include <stdio.h>
#define SIZE 6

char* getInput() {
	return "vvvvvv\0";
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

int processInput(char *input) {
	int count = 0;
	char *p = input;
	int current = 0;
	while (*p) {
		char nextChar = *p++;
		int next = getNumber(nextChar);
		count += getMovement(current, next);
		current = next;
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
	int result = processInput(input);
	printf("%d\n", result);
}

