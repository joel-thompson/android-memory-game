# Color & Direction: dual change detection

[Catalog](../README.md) · [Controls](../rg477v-controller-design.md) · [Progress](../training-protocols.md)

**Player rule:** remember both the color and orientation of each arrow. After a delay, one arrow returns in its old location. Judge which way each feature shifted.

## Worked round

Imagine a blue arrow pointing up in the top-left cell and an orange arrow pointing left in the bottom-right cell. They vanish. A probe returns at top left, now pointing up-right and shifted one step **clockwise on the displayed hue wheel** from the original blue. The correct responses are clockwise for direction and clockwise for color. Other rounds may require opposite responses.

This is not a generic same/different game. With a circular scale, use the shorter rotation and avoid an exact half-turn or zero shift when demanding a direction.

## Research

[Rennie & Astle](../references.md#g6) randomly assigned participants to color, orientation, dual-feature or digit-span practice. There were 168 analyzed adults aged 18–35. The dual group trained for 12 sessions of approximately 20–25 minutes, adapting the number of items. The assessment presented arrays briefly (600 ms), then a delay and a single probe.

Dual practice led to higher accuracy than digit-span practice on both separate feature tests. Training only one feature did not reliably transfer to the other. Some single-feature training also helped in a dual context. The comparisons were **very close to the trained task**. The study could not settle whether participants remembered more items or represented them more precisely. Incomplete data and attrition also limit interpretation.

## Proposed RG477V version

- Begin with a visible example pair, one arrow and large offsets. Teach the reference wheel without a memory delay. Keep two response prompts in a predictable order within a block; clearly label the current feature.
- D-pad left/right selects **counterclockwise / clockwise**, Confirm accepts. Offer direct shoulder buttons. Let the player enter the two answers sequentially. No need to rotate a stick to an exact angle or tap a hue.
- Use a large reference wheel for color and a separate direction reference. Don't highlight the previous value. Keep probe position fixed relative to the memory array. Check that cue timing and wheel visibility work on a 4.7-inch screen.
- If colors are hard to distinguish, offer orientation-only or a separate pattern-and-direction variant with labeled discrete choices. A “changed / unchanged” version is also possible, but changes the decision rule. Neither replacement has the same evidence as the dual color task.

## Scoring and progression

Record orientation accuracy, color accuracy and the proportion of probes with both correct. For independent balanced choices, guessing both correctly is 25%; chance for one feature is 50%. Avoid always moving both features in the same direction.

Adapt set size first, not hue similarity, exposure and array size together. Keep a visible comparison round available. If it is hard even with both arrows visible, increase separation or switch variants instead of interpreting mistakes as a memory limitation.
