var lines = File.ReadAllLines("input");
Dictionary<int, int> counter = [];

foreach (var line in lines)
{
    var id = int.Parse(line);
    var value = counter.GetValueOrDefault(id, 0);
    value++;
    counter[id] = value;
}

//var ordered = counter.OrderByDescending(x => x.Value); // first star
var ordered = counter.OrderBy(x => x.Value); // second star

var picked = 0;
int[] values = [0,0,0];
foreach (var value in ordered)
{
    Console.WriteLine($"{picked}: {value.Key}");
    values[picked] = value.Key;
    picked++;
    if (picked >= 3) break;
}
Console.WriteLine($"total: {values[0]*values[1]*values[2]}");